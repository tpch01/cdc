package server_test

import (
	"io"
	stdhttp "net/http"
	"net/url"
	"strings"
	"testing"

	"cdc/internal/models"
)

func TestCommentVoteToggleFlow(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	au := seedUser(t, gdb, "autor")
	postID := seedPost(t, gdb, au, "short", "", "post votable", 1, 0)
	gdb.Create(&models.User{Username: "votante", PasswordHash: mustHash(t, "clave12345"), CreatedAt: models.Now()})
	token := loginAs(t, c, ts, "votante", "clave12345")

	root := commentOn(t, c, ts, token, postID, 0, "comentario a votar")

	vote := func(dir string) (int, string) {
		req, _ := stdhttp.NewRequest("POST", ts+"/comments/"+itoa(root)+"/vote?dir="+dir,
			strings.NewReader(url.Values{"csrf": {token}}.Encode()))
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

	st, body := vote("up")
	if st != stdhttp.StatusOK || !strings.Contains(body, `id="cvote-`) {
		t.Fatalf("voto up: status=%d body=%.200s", st, body)
	}
	if strings.Contains(body, " disabled") {
		t.Fatal("tras votar, el botón activo no debería quedar disabled (permite desvotar)")
	}
	var v models.CommentVote
	if err := gdb.Where("comment_id = ? AND user_id = ?", root, mustUserID(t, gdb, "votante")).First(&v).Error; err != nil {
		t.Fatalf("voto no guardado: %v", err)
	}
	if v.Value != 1 {
		t.Fatalf("el voto debería ser +1, es %d", v.Value)
	}
	var cm models.Comment
	gdb.First(&cm, root)
	if cm.Points != 1 {
		t.Fatalf("points debería ser 1, es %d", cm.Points)
	}

	vote("up")
	gdb.First(&cm, root)
	if cm.Points != 0 {
		t.Fatalf("toggle up debería dejar 0, es %d", cm.Points)
	}

	vote("down")
	gdb.First(&cm, root)
	if cm.Points != -1 {
		t.Fatalf("down debería dejar -1, es %d", cm.Points)
	}
	vote("up")
	gdb.First(&cm, root)
	if cm.Points != 1 {
		t.Fatalf("up tras down debería dejar 1, es %d", cm.Points)
	}
}

func TestCommentVoteUnauthenticated(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	au := seedUser(t, gdb, "autor")
	postID := seedPost(t, gdb, au, "short", "", "post", 1, 0)
	cm := models.Comment{PostID: postID, AuthorID: au, Content: "hola", CreatedAt: models.Now()}
	gdb.Create(&cm)

	vals := withCSRF(t, c, ts, nil)
	req, _ := stdhttp.NewRequest("POST", ts+"/comments/"+itoa(cm.ID)+"/vote?dir=up",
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

func TestCommentVoteMissing(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	gdb.Create(&models.User{Username: "votante2", PasswordHash: mustHash(t, "clave12345"), CreatedAt: models.Now()})
	token := loginAs(t, c, ts, "votante2", "clave12345")

	req, _ := stdhttp.NewRequest("POST", ts+"/comments/9999/vote?dir=up",
		strings.NewReader(url.Values{"csrf": {token}}.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusNotFound {
		t.Fatalf("votar un comentario inexistente debería dar 404, status=%d", res.StatusCode)
	}
}
