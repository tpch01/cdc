package server_test

import (
	"io"
	stdhttp "net/http"
	"strings"
	"testing"
)

func TestCoverEndpoint(t *testing.T) {
	s, _ := newTestServer(t)
	c, ts := newClient(t, s)
	res, err := c.Get(ts + "/covers/15.svg")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusOK {
		t.Fatalf("cover: status=%d", res.StatusCode)
	}
	if !strings.HasPrefix(string(body), "<svg") {
		t.Fatal("el cover debería ser un svg")
	}
	if ct := res.Header.Get("Content-Type"); !strings.Contains(ct, "image/svg+xml") {
		t.Fatalf("content-type inesperado: %q", ct)
	}
	if cc := res.Header.Get("Cache-Control"); !strings.Contains(cc, "max-age") {
		t.Fatal("el cover debería tener cache headers")
	}

	etag := res.Header.Get("ETag")
	if etag == "" {
		t.Fatal("el cover debería tener ETag")
	}
	req, _ := stdhttp.NewRequest("GET", ts+"/covers/15.svg", nil)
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

// Los avatares usan el mismo cache con ETag que las portadas.
func TestAvatarETag(t *testing.T) {
	s, _ := newTestServer(t)
	c, ts := newClient(t, s)
	res, err := c.Get(ts + "/avatars/autor.svg")
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	etag := res.Header.Get("ETag")
	if etag == "" {
		t.Fatal("el avatar debería tener ETag")
	}
	req, _ := stdhttp.NewRequest("GET", ts+"/avatars/autor.svg", nil)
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
