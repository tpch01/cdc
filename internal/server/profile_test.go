package server_test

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

	for _, path := range []string{"/u/autor", "/users/autor"} {
		t.Run(path, func(t *testing.T) {
			res, err := c.Get(ts + path)
			if err != nil {
				t.Fatal(err)
			}
			body, _ := io.ReadAll(res.Body)
			res.Body.Close()
			if res.StatusCode != stdhttp.StatusOK {
				t.Fatalf("perfil %s: status=%d", path, res.StatusCode)
			}
			if !strings.Contains(string(body), "@autor") || !strings.Contains(string(body), "un post de perfil") {
				t.Fatalf("el perfil %s debería mostrar el usuario y sus posts", path)
			}
			if !strings.Contains(string(body), "posts: 1") {
				t.Fatalf("el perfil %s debería mostrar el contador de posts", path)
			}
		})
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
