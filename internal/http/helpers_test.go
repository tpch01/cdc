package http_test

import (
	"io"
	stdhttp "net/http"
	"net/url"
	"testing"
)

// loginAs registra la sesión y devuelve un CSRF válido post-login.
func loginAs(t *testing.T, c *stdhttp.Client, ts, user, pass string) string {
	t.Helper()
	res, err := c.Get(ts + "/login")
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()

	vals := url.Values{"username": {user}, "password": {pass}}
	res, err = c.PostForm(ts+"/login", vals)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusSeeOther {
		t.Fatalf("login: status %d", res.StatusCode)
	}
	return homeCSRF(t, c, ts)
}

// homeCSRF obtiene un token CSRF válido para la sesión actual.
func homeCSRF(t *testing.T, c *stdhttp.Client, ts string) string {
	t.Helper()
	res, err := c.Get(ts + "/")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	return getCSRF(t, string(body))
}