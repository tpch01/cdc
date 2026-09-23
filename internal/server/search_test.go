package server_test

import (
	"fmt"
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

// La tab de usuarios pagina y la de posts enlaza a "ver todos".
func TestSearchUsersPaginates(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	for i := 1; i <= 21; i++ {
		seedUser(t, gdb, fmt.Sprintf("user%02d", i))
	}

	posts := getBody(t, c, ts+"/buscar?q=user")
	if !strings.Contains(posts, "ver todos los usuarios (21)") {
		t.Fatalf("la tab de posts debería enlazar a todos los usuarios; body: %.400s", posts)
	}

	page1 := getBody(t, c, ts+"/buscar?q=user&tipo=usuarios")
	if !strings.Contains(page1, `href="/buscar?q=user&amp;tipo=usuarios&amp;pagina=2"`) {
		t.Fatalf("la tab de usuarios debería enlazar a la página 2; body: %.400s", page1)
	}
	if strings.Contains(page1, `href="/u/user21"`) {
		t.Fatalf("la página 1 no debería traer al último usuario; body: %.400s", page1)
	}

	page2 := getBody(t, c, ts+"/buscar?q=user&tipo=usuarios&pagina=2")
	if !strings.Contains(page2, `href="/u/user21"`) {
		t.Fatalf("la página 2 debería traer al último usuario; body: %.400s", page2)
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
