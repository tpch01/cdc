package server_test

import (
	"io"
	stdhttp "net/http"
	"net/url"
	"strings"
	"testing"

	"cdc/internal/models"
)

func mustRegister(t *testing.T, c *stdhttp.Client, ts, user, pass string) {
	t.Helper()
	res, err := c.Get(ts + "/register")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	token := getCSRF(t, string(body))
	vals := url.Values{"username": {user}, "password": {pass}, "password2": {pass}, "csrf": {token}}
	res, err = c.PostForm(ts+"/register", vals)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != stdhttp.StatusSeeOther {
		body, _ := io.ReadAll(res.Body)
		t.Fatalf("register: status %d, body: %s", res.StatusCode, body)
	}
}

func TestRegisterLoginLogout(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)

	mustRegister(t, c, ts, "tester", "clave12345")

	var u models.User
	if err := gdb.Where("username = ?", "tester").First(&u).Error; err != nil {
		t.Fatalf("usuario no creado: %v", err)
	}

	res, err := c.Get(ts + "/")
	if err != nil {
		t.Fatal(err)
	}
	home, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if !strings.Contains(string(home), `action="/logout"`) {
		t.Fatal("el home no muestra la sesión activa")
	}

	vals := url.Values{"csrf": {getCSRF(t, string(home))}}
	res, err = c.PostForm(ts+"/logout", vals)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	res, err = c.Get(ts + "/")
	if err != nil {
		t.Fatal(err)
	}
	home2, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if strings.Contains(string(home2), `action="/logout"`) {
		t.Fatal("después del logout el usuario sigue logueado")
	}
}

func TestRegisterValidation(t *testing.T) {
	s, _ := newTestServer(t)
	c, ts := newClient(t, s)

	res, _ := c.Get(ts + "/register")
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	token := getCSRF(t, string(body))

	cases := []struct{ user, pass string }{
		{"ab", "clave12345"},
		{"nombre con espacios", "clave12345"},
		{"tester!", "clave12345"},
		{"tester", "corta"},
		{"Tester", "clave12345"},
		{"tester", "clave12345"},
	}
	for i, tc := range cases {
		vals := url.Values{"username": {tc.user}, "password": {tc.pass}, "password2": {tc.pass}, "csrf": {token}}
		res, err := c.PostForm(ts+"/register", vals)
		if err != nil {
			t.Fatal(err)
		}
		body, _ := io.ReadAll(res.Body)
		res.Body.Close()
		if i == 4 {
			if res.StatusCode != stdhttp.StatusSeeOther {
				t.Errorf("caso %d (%s): se esperaba redirect, status %d", i, tc.user, res.StatusCode)
			}
			res, _ := c.Get(ts + "/register")
			body, _ := io.ReadAll(res.Body)
			res.Body.Close()
			token = getCSRF(t, string(body))
			continue
		}
		if i == 5 {
			if res.StatusCode != stdhttp.StatusUnprocessableEntity {
				t.Errorf("caso %d (%s): se esperaba 422 por duplicado, status %d", i, tc.user, res.StatusCode)
			}
			continue
		}
		if res.StatusCode != stdhttp.StatusUnprocessableEntity {
			t.Errorf("caso %d (%q): se esperaba 422, status %d, body: %s", i, tc.user, res.StatusCode, body)
		}
	}
}

func TestLoginWrongPassword(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	gdb.Create(&models.User{Username: "admin", PasswordHash: mustHash(t, "correcta"), CreatedAt: models.Now()})

	res, _ := c.Get(ts + "/login")
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	getCSRF(t, string(body))

	vals := url.Values{"username": {"admin"}, "password": {"incorrecta"}}
	res, err := c.PostForm(ts+"/login", vals)
	if err != nil {
		t.Fatal(err)
	}
	body, _ = io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusUnprocessableEntity || !strings.Contains(string(body), "contraseña") {
		t.Fatalf("login con password mala debería fallar con mensaje; status=%d", res.StatusCode)
	}
}

func TestCSRFRejectsBadToken(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	gdb.Create(&models.User{Username: "csrfuser", PasswordHash: mustHash(t, "clave12345"), CreatedAt: models.Now()})
	loginAs(t, c, ts, "csrfuser", "clave12345")

	vals := url.Values{"kind": {"short"}, "content": {"x"}, "csrf": {"token-falso"}}
	res, err := c.PostForm(ts+"/posts", vals)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusForbidden {
		t.Fatalf("un POST con CSRF inválido debería dar 403, status=%d", res.StatusCode)
	}
}
