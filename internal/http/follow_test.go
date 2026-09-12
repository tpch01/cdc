package http_test

import (
	"io"
	stdhttp "net/http"
	"net/url"
	"strings"
	"testing"

	"cdc/internal/models"
)

func TestFollowToggle(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	gdb.Create(&models.User{Username: "seguidor", PasswordHash: mustHash(t, "clave12345"), CreatedAt: models.Now()})
	gdb.Create(&models.User{Username: "famoso", PasswordHash: "x", CreatedAt: models.Now()})
	token := loginAs(t, c, ts, "seguidor", "clave12345")

	post := func() (int, string) {
		req, _ := stdhttp.NewRequest("POST", ts+"/users/famoso/follow", strings.NewReader(url.Values{"csrf": {token}}.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		res, err := c.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		body, _ := io.ReadAll(res.Body)
		res.Body.Close()
		return res.StatusCode, string(body)
	}

	st, body := post()
	if st != stdhttp.StatusOK || !strings.Contains(body, "siguiendo") {
		t.Fatalf("primer follow: status=%d body=%.200s", st, body)
	}
	seguidor := mustUserID(t, gdb, "seguidor")
	famoso := mustUserID(t, gdb, "famoso")
	var f models.Follow
	if err := gdb.Where("follower_id = ? AND followee_id = ?", seguidor, famoso).First(&f).Error; err != nil {
		t.Fatalf("follow no guardado: %v", err)
	}

	st, body = post()
	if st != stdhttp.StatusOK || !strings.Contains(body, "seguir") {
		t.Fatalf("unfollow: status=%d body=%.200s", st, body)
	}
	if err := gdb.Where("follower_id = ? AND followee_id = ?", seguidor, famoso).First(&models.Follow{}).Error; err == nil {
		t.Fatal("el follow debería haberse borrado")
	}
}

func TestFollowSelfRejected(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	gdb.Create(&models.User{Username: "solo", PasswordHash: mustHash(t, "clave12345"), CreatedAt: models.Now()})
	token := loginAs(t, c, ts, "solo", "clave12345")

	req, _ := stdhttp.NewRequest("POST", ts+"/users/solo/follow", strings.NewReader(url.Values{"csrf": {token}}.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusBadRequest {
		t.Fatalf("seguirse a uno mismo debería dar 400, status=%d", res.StatusCode)
	}
}

func TestFollowUnknownUser(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	gdb.Create(&models.User{Username: "alguien", PasswordHash: mustHash(t, "clave12345"), CreatedAt: models.Now()})
	token := loginAs(t, c, ts, "alguien", "clave12345")

	req, _ := stdhttp.NewRequest("POST", ts+"/users/noexiste/follow", strings.NewReader(url.Values{"csrf": {token}}.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusNotFound {
		t.Fatalf("seguir a un usuario inexistente debería dar 404, status=%d", res.StatusCode)
	}
}