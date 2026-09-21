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
}
