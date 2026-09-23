package server_test

import (
	"io"
	stdhttp "net/http"
	"strings"
	"testing"
)

func TestStaticETagRevalidation(t *testing.T) {
	s, _ := newTestServer(t)
	c, ts := newClient(t, s)

	res, err := c.Get(ts + "/static/css/style.css")
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusOK {
		t.Fatalf("style.css: status=%d", res.StatusCode)
	}
	etag := res.Header.Get("ETag")
	if etag == "" {
		t.Fatal("style.css debería tener ETag")
	}
	if ct := res.Header.Get("Content-Type"); !strings.Contains(ct, "text/css") {
		t.Fatalf("content-type inesperado: %q", ct)
	}

	req, _ := stdhttp.NewRequest("GET", ts+"/static/css/style.css", nil)
	req.Header.Set("If-None-Match", etag)
	res, err = c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusNotModified {
		t.Fatalf("con If-None-Match debería dar 304, status=%d", res.StatusCode)
	}
}

func TestStaticHtmxErrorsJS(t *testing.T) {
	s, _ := newTestServer(t)
	c, ts := newClient(t, s)
	res, err := c.Get(ts + "/static/js/htmx-errors.js")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusOK {
		t.Fatalf("htmx-errors.js: status=%d", res.StatusCode)
	}
	if ct := res.Header.Get("Content-Type"); !strings.Contains(ct, "text/javascript") {
		t.Fatalf("content-type inesperado: %q", ct)
	}
	// El asset debe llegar entero: sin el listener de errores el toast no
	// muestra nada y un archivo vacío pasaría el test de content-type.
	for _, want := range []string{"htmx-toast", "htmx:responseError", "htmx:sendError"} {
		if !strings.Contains(string(body), want) {
			t.Errorf("htmx-errors.js debería contener %q", want)
		}
	}
}

func TestStaticUnknownFile(t *testing.T) {
	s, _ := newTestServer(t)
	c, ts := newClient(t, s)
	res, err := c.Get(ts + "/static/no-existe.css")
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusNotFound {
		t.Fatalf("estático inexistente debería dar 404, status=%d", res.StatusCode)
	}
}

func TestStaticThemeJS(t *testing.T) {
	s, _ := newTestServer(t)
	c, ts := newClient(t, s)
	res, err := c.Get(ts + "/static/js/theme.js")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusOK {
		t.Fatalf("theme.js: status=%d", res.StatusCode)
	}
	if ct := res.Header.Get("Content-Type"); !strings.Contains(ct, "text/javascript") {
		t.Fatalf("content-type inesperado: %q", ct)
	}
	for _, want := range []string{"data-tema", "data-theme", "matchMedia"} {
		if !strings.Contains(string(body), want) {
			t.Errorf("theme.js debería contener %q", want)
		}
	}
}
