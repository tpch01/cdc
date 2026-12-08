package server_test

import (
	"io"
	stdhttp "net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"regexp"
	"testing"

	"gorm.io/gorm"

	"cdc/internal/auth"
	"cdc/internal/dbtest"
	app "cdc/internal/server"
)

var testSecret = []byte("test-secret")

func newTestServer(t *testing.T) (*app.Server, *gorm.DB) {
	t.Helper()
	return newTestServerWith(t, app.Options{})
}

// newTestServerWith permite ajustar las opciones del servidor en tests.
func newTestServerWith(t *testing.T, opts app.Options) (*app.Server, *gorm.DB) {
	t.Helper()
	gdb := dbtest.OpenTest(t)
	return app.NewServer(gdb, testSecret, opts), gdb
}

func newClient(t *testing.T, s *app.Server) (*stdhttp.Client, string) {
	t.Helper()
	ts := httptest.NewServer(s)
	t.Cleanup(ts.Close)
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	return &stdhttp.Client{
		Jar: jar,
		CheckRedirect: func(req *stdhttp.Request, via []*stdhttp.Request) error {
			return stdhttp.ErrUseLastResponse
		},
	}, ts.URL
}

var csrfRe = regexp.MustCompile(`name="csrf" content="([^"]+)"`)

func getCSRF(t *testing.T, body string) string {
	t.Helper()
	m := csrfRe.FindStringSubmatch(body)
	if m == nil {
		t.Fatal("no se encontró el token csrf en el body")
	}
	return m[1]
}

func mustHash(t *testing.T, pw string) string {
	t.Helper()
	h, err := auth.HashPassword(pw)
	if err != nil {
		t.Fatal(err)
	}
	return h
}

// loginAs registra la sesión y devuelve un CSRF válido post-login.
func loginAs(t *testing.T, c *stdhttp.Client, ts, user, pass string) string {
	t.Helper()
	if res := postLogin(t, c, ts, user, pass); res.StatusCode != stdhttp.StatusSeeOther {
		t.Fatalf("login: status %d", res.StatusCode)
	}
	return homeCSRF(t, c, ts)
}

// readBody lee y cierra una respuesta ya obtenida.
func readBody(t *testing.T, res *stdhttp.Response) string {
	t.Helper()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	return string(body)
}

// pageCSRF lee el token csrf del meta de una página.
func pageCSRF(t *testing.T, c *stdhttp.Client, url string) string {
	t.Helper()
	res, err := c.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	return getCSRF(t, string(body))
}

// withCSRF agrega el token anónimo a los valores de un POST sin sesión: el
// token se lee del meta csrf con el mismo cliente que hace el POST.
func withCSRF(t *testing.T, c *stdhttp.Client, ts string, vals url.Values) url.Values {
	t.Helper()
	if vals == nil {
		vals = url.Values{}
	}
	if vals.Get("csrf") == "" {
		vals.Set("csrf", pageCSRF(t, c, ts+"/"))
	}
	return vals
}

// postLogin hace el POST de /login con el token anónimo vigente (el body queda
// cerrado: para leer la respuesta usar el cliente directo).
func postLogin(t *testing.T, c *stdhttp.Client, ts, user, pass string) *stdhttp.Response {
	t.Helper()
	vals := url.Values{
		"username": {user}, "password": {pass},
		"csrf": {pageCSRF(t, c, ts+"/login")},
	}
	res, err := c.PostForm(ts+"/login", vals)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	return res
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
