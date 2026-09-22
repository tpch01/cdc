package server_test

import (
	"fmt"
	"io"
	stdhttp "net/http"
	"net/url"
	"strings"
	"testing"

	"gorm.io/gorm"

	"cdc/internal/models"
)

func itoa(n uint) string { return fmt.Sprintf("%d", n) }

func TestVoteFormWorksWithoutJS(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	au := seedUser(t, gdb, "autor")
	id := seedPost(t, gdb, au, "short", "", "votable", 1, 0)

	res, err := c.Get(ts + "/posts/" + itoa(id))
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	want := `method="post" action="/posts/` + itoa(id) + `/vote?dir=up"`
	if !strings.Contains(string(body), want) {
		t.Fatalf("el form de voto debería funcionar sin JS (%s); body: %.400s", want, body)
	}
}

func mustUserID(t *testing.T, gdb *gorm.DB, username string) uint {
	t.Helper()
	var u models.User
	if err := gdb.Where("username = ?", username).First(&u).Error; err != nil {
		t.Fatal(err)
	}
	return u.ID
}

func TestVoteUnauthenticated(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	au := seedUser(t, gdb, "autor")
	id := seedPost(t, gdb, au, "short", "", "votable", 1, 0)

	vals := withCSRF(t, c, ts, nil)
	req, _ := stdhttp.NewRequest("POST", ts+"/posts/"+itoa(id)+"/vote?dir=up",
		strings.NewReader(vals.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusUnauthorized {
		t.Fatalf("votar sin sesión debería dar 401, status=%d", res.StatusCode)
	}
}

func TestVoteToggleFlow(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	au := seedUser(t, gdb, "autor")
	id := seedPost(t, gdb, au, "short", "", "votable", 1, 0)

	gdb.Create(&models.User{Username: "votante", PasswordHash: mustHash(t, "clave12345"), CreatedAt: models.Now()})
	token := loginAs(t, c, ts, "votante", "clave12345")

	post := func(dir string) (int, string) {
		vals := url.Values{"csrf": {token}}
		req, _ := stdhttp.NewRequest("POST", ts+"/posts/"+itoa(id)+"/vote?dir="+dir, strings.NewReader(vals.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("HX-Request", "true")
		res, err := c.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		body, _ := io.ReadAll(res.Body)
		res.Body.Close()
		return res.StatusCode, string(body)
	}

	st, body := post("up")
	if st != stdhttp.StatusOK || !strings.Contains(body, `id="vote-`) {
		t.Fatalf("voto up: status=%d body=%.200s", st, body)
	}
	if strings.Contains(body, " disabled") {
		t.Fatal("tras votar, el botón activo no debería quedar disabled (permite desvotar)")
	}
	var v models.Vote
	if err := gdb.Where("post_id = ? AND user_id = ?", id, mustUserID(t, gdb, "votante")).First(&v).Error; err != nil {
		t.Fatalf("voto no guardado: %v", err)
	}
	if v.Value != 1 {
		t.Fatalf("voto debería ser +1, es %d", v.Value)
	}
	var p models.Post
	gdb.First(&p, id)
	if p.Points != 1 {
		t.Fatalf("points debería ser 1, es %d", p.Points)
	}

	post("up")
	gdb.First(&p, id)
	if p.Points != 0 {
		t.Fatalf("toggle up debería dejar 0, es %d", p.Points)
	}
	if err := gdb.Where("post_id = ? AND user_id = ?", id, mustUserID(t, gdb, "votante")).First(&models.Vote{}).Error; err == nil {
		t.Fatal("el voto debería haberse borrado")
	}

	post("down")
	gdb.First(&p, id)
	if p.Points != -1 {
		t.Fatalf("down debería dejar -1, es %d", p.Points)
	}
	post("up")
	gdb.First(&p, id)
	if p.Points != 1 {
		t.Fatalf("up tras down debería dejar 1, es %d", p.Points)
	}
}

func TestVoteInvalidDir(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	au := seedUser(t, gdb, "autor")
	id := seedPost(t, gdb, au, "short", "", "votable", 1, 0)
	gdb.Create(&models.User{Username: "votante2", PasswordHash: mustHash(t, "clave12345"), CreatedAt: models.Now()})
	token := loginAs(t, c, ts, "votante2", "clave12345")

	req, _ := stdhttp.NewRequest("POST", ts+"/posts/"+itoa(id)+"/vote?dir=lateral", strings.NewReader(url.Values{"csrf": {token}}.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusBadRequest {
		t.Fatalf("dir inválida debería dar 400, status=%d", res.StatusCode)
	}
}

func TestVoteMissingPost(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	gdb.Create(&models.User{Username: "votante3", PasswordHash: mustHash(t, "clave12345"), CreatedAt: models.Now()})
	token := loginAs(t, c, ts, "votante3", "clave12345")

	req, _ := stdhttp.NewRequest("POST", ts+"/posts/9999/vote?dir=up",
		strings.NewReader(url.Values{"csrf": {token}}.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("HX-Request", "true")
	res, err := c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusNotFound {
		t.Fatalf("votar un post inexistente debería dar 404, status=%d", res.StatusCode)
	}
}
