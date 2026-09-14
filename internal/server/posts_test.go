package server_test

import (
	"io"
	stdhttp "net/http"
	"net/url"
	"strings"
	"testing"

	"cdc/internal/models"
)

func usermodel(t *testing.T, user, pass string) *models.User {
	t.Helper()
	return &models.User{Username: user, PasswordHash: mustHash(t, pass), CreatedAt: models.Now()}
}

func publishForm(c *stdhttp.Client, ts, token string, vals url.Values) (*stdhttp.Response, []byte) {
	vals["csrf"] = []string{token}
	res, err := c.PostForm(ts+"/posts", vals)
	if err != nil {
		return nil, nil
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	return res, body
}

func TestPublishShortPost(t *testing.T) {
	s, _ := newTestServer(t)
	c, ts := newClient(t, s)
	mustRegister(t, c, ts, "autor", "clave12345")
	token := homeCSRF(t, c, ts)

	res, body := publishForm(c, ts, token, url.Values{
		"kind": {"short"}, "content": {"hola mundo corto"},
	})
	if res.StatusCode != stdhttp.StatusSeeOther || res.Header.Get("Location") != "/" {
		t.Fatalf("short: se esperaba 303 a /, status=%d loc=%q body=%.200s", res.StatusCode, res.Header.Get("Location"), body)
	}
}

func TestPublishLongPostRedirectsToDetail(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	gdb.Create(usermodel(t, "autor2", "clave12345"))
	token := loginAs(t, c, ts, "autor2", "clave12345")

	res, _ := publishForm(c, ts, token, url.Values{
		"kind": {"long"}, "title": {"Mi post largo"}, "content": {strings.Repeat("a", 50)},
	})
	if res.StatusCode != stdhttp.StatusSeeOther {
		t.Fatalf("long: se esperaba 303, status=%d", res.StatusCode)
	}
	loc := res.Header.Get("Location")
	if !strings.HasPrefix(loc, "/posts/") {
		t.Fatalf("long: se esperaba redirect a /posts/{id}, loc=%q", loc)
	}
}

func TestPublishValidation(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	gdb.Create(usermodel(t, "autor3", "clave12345"))
	token := loginAs(t, c, ts, "autor3", "clave12345")

	cases := []url.Values{
		{"kind": {"short"}, "content": {""}},
		{"kind": {"short"}, "content": {strings.Repeat("x", 301)}},
		{"kind": {"long"}, "content": {strings.Repeat("x", 300)}},
		{"kind": {"long"}, "title": {"t"}, "content": {strings.Repeat("x", 10001)}},
		{"kind": {"bogus"}, "content": {"x"}},
	}
	for i, vals := range cases {
		res, body := publishForm(c, ts, token, vals)
		if res.StatusCode != stdhttp.StatusUnprocessableEntity {
			t.Errorf("caso %d: se esperaba 422, status=%d body=%.120s", i, res.StatusCode, body)
		}
	}
}

func TestPublishRequiresLogin(t *testing.T) {
	s, _ := newTestServer(t)
	c, ts := newClient(t, s)
	res, _ := publishForm(c, ts, "", url.Values{"kind": {"short"}, "content": {"x"}})
	if res.StatusCode != stdhttp.StatusUnauthorized {
		t.Fatalf("publicar sin login debería dar 401, status=%d", res.StatusCode)
	}
}
