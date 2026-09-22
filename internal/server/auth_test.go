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

	cases := []struct {
		name       string
		user, pass string
		wantStatus int
	}{
		{"usuario muy corto", "ab", "clave12345", stdhttp.StatusUnprocessableEntity},
		{"usuario con espacios", "nombre con espacios", "clave12345", stdhttp.StatusUnprocessableEntity},
		{"usuario con símbolo", "tester!", "clave12345", stdhttp.StatusUnprocessableEntity},
		{"clave corta", "tester", "corta", stdhttp.StatusUnprocessableEntity},
		{"clave corta multibyte", "tester", "áéíó", stdhttp.StatusUnprocessableEntity},
		{"registro válido", "Tester", "clave12345", stdhttp.StatusSeeOther},
		{"usuario duplicado", "Tester", "clave12345", stdhttp.StatusUnprocessableEntity},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			vals := url.Values{"username": {tc.user}, "password": {tc.pass}, "password2": {tc.pass}, "csrf": {token}}
			res, err := c.PostForm(ts+"/register", vals)
			if err != nil {
				t.Fatal(err)
			}
			body, _ := io.ReadAll(res.Body)
			res.Body.Close()
			if res.StatusCode != tc.wantStatus {
				t.Errorf("%s: se esperaba %d, status %d, body: %s", tc.user, tc.wantStatus, res.StatusCode, body)
			}
			if res.StatusCode == stdhttp.StatusSeeOther {
				res, _ := c.Get(ts + "/register")
				body, _ := io.ReadAll(res.Body)
				res.Body.Close()
				token = getCSRF(t, string(body))
			}
		})
	}
}

func TestLoginWrongPassword(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	gdb.Create(&models.User{Username: "admin", PasswordHash: mustHash(t, "correcta"), CreatedAt: models.Now()})

	token := pageCSRF(t, c, ts+"/login")
	vals := url.Values{"username": {"admin"}, "password": {"incorrecta"}, "csrf": {token}}
	res, err := c.PostForm(ts+"/login", vals)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusUnprocessableEntity || !strings.Contains(string(body), "contraseña") {
		t.Fatalf("login con password mala debería fallar con mensaje; status=%d", res.StatusCode)
	}
}

// El login anónimo también exige CSRF: sin token, un sitio externo podría
// forzar la sesión de la víctima en la cuenta del atacante.
func TestLoginRejectsMissingCSRF(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	gdb.Create(&models.User{Username: "admin", PasswordHash: mustHash(t, "correcta"), CreatedAt: models.Now()})

	res, err := c.PostForm(ts+"/login", url.Values{"username": {"admin"}, "password": {"correcta"}})
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusForbidden {
		t.Fatalf("login sin token debería dar 403, status=%d", res.StatusCode)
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
