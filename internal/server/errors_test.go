package server_test

import (
	"io"
	stdhttp "net/http"
	"strings"
	"testing"

	"cdc/internal/models"
)

func TestUnknownRouteReturns404(t *testing.T) {
	s, _ := newTestServer(t)
	c, ts := newClient(t, s)

	for _, path := range []string{"/ruta/que/no/existe", "/posts/abc/extra"} {
		t.Run(path, func(t *testing.T) {
			res, err := c.Get(ts + path)
			if err != nil {
				t.Fatal(err)
			}
			body, _ := io.ReadAll(res.Body)
			res.Body.Close()
			if res.StatusCode != stdhttp.StatusNotFound {
				t.Errorf("se esperaba 404, status=%d", res.StatusCode)
			}
			if !strings.Contains(string(body), "404") {
				t.Error("la respuesta debería ser la página 404")
			}
		})
	}
}

func TestHXRequestErrorIsPlainText(t *testing.T) {
	s, _ := newTestServer(t)
	c, ts := newClient(t, s)

	req, _ := stdhttp.NewRequest("GET", ts+"/ruta/que/no/existe", nil)
	req.Header.Set("HX-Request", "true")
	res, err := c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusNotFound {
		t.Fatalf("se esperaba 404, status=%d", res.StatusCode)
	}
	if strings.Contains(string(body), "<html") {
		t.Fatal("un error en petición htmx no debería devolver la página completa")
	}
	if !strings.Contains(string(body), "esa página no existe") {
		t.Fatalf("debería traer el mensaje plano, body=%q", body)
	}
}

func TestSecurityHeaders(t *testing.T) {
	s, _ := newTestServer(t)
	c, ts := newClient(t, s)

	res, err := c.Get(ts + "/")
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	for _, h := range []string{
		"Content-Security-Policy",
		"X-Content-Type-Options",
		"X-Frame-Options",
		"Referrer-Policy",
	} {
		if res.Header.Get(h) == "" {
			t.Errorf("falta el header %s", h)
		}
	}
	if csp := res.Header.Get("Content-Security-Policy"); !strings.Contains(csp, "object-src 'none'") {
		t.Errorf("la CSP debería incluir object-src 'none': %q", csp)
	}
	if res.Header.Get("Strict-Transport-Security") != "" {
		t.Error("HSTS no debería ir en HTTP plano")
	}
}

func TestServerErrorOnClosedDB(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	sqlDB, err := gdb.DB()
	if err != nil {
		t.Fatal(err)
	}
	if err := sqlDB.Close(); err != nil {
		t.Fatal(err)
	}

	res, err := c.Get(ts + "/")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusInternalServerError {
		t.Fatalf("con la BD cerrada debería dar 500, status=%d", res.StatusCode)
	}
	if !strings.Contains(string(body), "500") {
		t.Fatal("la respuesta debería ser la página 500")
	}
}

// Con una sesión válida, un fallo de la base es un 500 y no un anónimo
// silencioso que perdería la sesión sin avisar.
func TestSessionDBErrorIsServerError(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	gdb.Create(&models.User{Username: "tester", PasswordHash: mustHash(t, "clave12345"), CreatedAt: models.Now()})
	loginAs(t, c, ts, "tester", "clave12345")

	sqlDB, err := gdb.DB()
	if err != nil {
		t.Fatal(err)
	}
	if err := sqlDB.Close(); err != nil {
		t.Fatal(err)
	}

	res, err := c.Get(ts + "/")
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusInternalServerError {
		t.Fatalf("con la BD rota y sesión debería dar 500, status=%d", res.StatusCode)
	}
}

func TestSecurityHeadersOnEarlyRejection(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	gdb.Create(&models.User{Username: "tester", PasswordHash: mustHash(t, "clave12345"), CreatedAt: models.Now()})
	loginAs(t, c, ts, "tester", "clave12345")

	res, _ := c.PostForm(ts+"/settings", map[string][]string{
		"theme": {"claro"},
		"csrf":  {"malo"},
	})
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusForbidden {
		t.Fatalf("csrf inválido: status=%d", res.StatusCode)
	}
	if res.Header.Get("Content-Security-Policy") == "" {
		t.Fatal("los headers de seguridad deberían aplicarse también en un 403 temprano")
	}
}

func TestNotFoundKeepsAppearanceFromCookie(t *testing.T) {
	s, _ := newTestServer(t)
	c, ts := newClient(t, s)

	req, _ := stdhttp.NewRequest("GET", ts+"/ruta/que/no/existe", nil)
	req.AddCookie(&stdhttp.Cookie{Name: "cdc_tema", Value: "yotsuba"})
	req.AddCookie(&stdhttp.Cookie{Name: "cdc_theme", Value: "oscuro"})
	res, err := c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusNotFound {
		t.Fatalf("se esperaba 404, status=%d", res.StatusCode)
	}
	html := string(body)
	if !strings.Contains(html, `data-tema="yotsuba"`) || !strings.Contains(html, `data-theme="oscuro"`) {
		t.Fatalf("la 404 debería conservar la paleta y el modo de las cookies; body: %.300s", html)
	}
}
