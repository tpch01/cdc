package server_test

import (
	"io"
	stdhttp "net/http"
	"strings"
	"testing"
)

func TestSearchUsersAndPosts(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	au := seedUser(t, gdb, "damasko")
	seedPost(t, gdb, au, "short", "", "palabrita rara en el post", 1, 0)
	seedPost(t, gdb, au, "long", "Otro título", "sin coincidencia", 1, 0)

	res, err := c.Get(ts + "/buscar?q=palabrita")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusOK {
		t.Fatalf("buscar: status=%d", res.StatusCode)
	}
	if !strings.Contains(string(body), "palabrita rara en el post") {
		t.Fatal("debería encontrar el post por contenido")
	}
	if strings.Contains(string(body), "sin coincidencia") {
		t.Fatal("no debería mostrar posts que no coinciden")
	}

	res, _ = c.Get(ts + "/buscar?q=damasko")
	body, _ = io.ReadAll(res.Body)
	res.Body.Close()
	if !strings.Contains(string(body), "@damasko") {
		t.Fatal("debería encontrar al usuario por username")
	}
}

func TestSearchTooShort(t *testing.T) {
	s, _ := newTestServer(t)
	c, ts := newClient(t, s)
	res, _ := c.Get(ts + "/buscar?q=a")
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if !strings.Contains(string(body), "2 caracteres") {
		t.Fatal("búsqueda de 1 carácter debería avisar el mínimo")
	}
}
