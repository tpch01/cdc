package http_test

import (
	"io"
	stdhttp "net/http"
	"strings"
	"testing"
)

func TestProfilePage(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	au := seedUser(t, gdb, "autor")
	seedPost(t, gdb, au, "short", "", "un post de perfil", 1, 0)

	res, err := c.Get(ts + "/users/autor")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusOK {
		t.Fatalf("perfil: status=%d", res.StatusCode)
	}
	if !strings.Contains(string(body), "@autor") || !strings.Contains(string(body), "un post de perfil") {
		t.Fatal("el perfil debería mostrar el usuario y sus posts")
	}
	if !strings.Contains(string(body), "posts: 1") {
		t.Fatal("el perfil debería mostrar el contador de posts")
	}
}

func TestProfileUnknownUser(t *testing.T) {
	s, _ := newTestServer(t)
	c, ts := newClient(t, s)
	res, _ := c.Get(ts + "/users/noexiste")
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusNotFound {
		t.Fatalf("usuario inexistente debería dar 404, status=%d", res.StatusCode)
	}
}

func TestAvatarEndpoint(t *testing.T) {
	s, _ := newTestServer(t)
	c, ts := newClient(t, s)
	res, err := c.Get(ts + "/avatars/tomi.svg")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusOK {
		t.Fatalf("avatar: status=%d", res.StatusCode)
	}
	if !strings.HasPrefix(string(body), "<svg") {
		t.Fatal("el avatar debería ser un svg")
	}
	if cc := res.Header.Get("Cache-Control"); !strings.Contains(cc, "max-age") {
		t.Fatal("el avatar debería tener cache headers")
	}
}