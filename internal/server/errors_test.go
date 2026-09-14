package server_test

import (
	"io"
	stdhttp "net/http"
	"strings"
	"testing"
)

func TestUnknownRouteReturns404(t *testing.T) {
	s, _ := newTestServer(t)
	c, ts := newClient(t, s)

	for _, path := range []string{"/ruta/que/no/existe", "/posts/abc/extra"} {
		res, err := c.Get(ts + path)
		if err != nil {
			t.Fatal(err)
		}
		body, _ := io.ReadAll(res.Body)
		res.Body.Close()
		if res.StatusCode != stdhttp.StatusNotFound {
			t.Errorf("%s: se esperaba 404, status=%d", path, res.StatusCode)
		}
		if !strings.Contains(string(body), "404") {
			t.Errorf("%s: la respuesta debería ser la página 404", path)
		}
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
