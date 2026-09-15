package server_test

import (
	"io"
	stdhttp "net/http"
	"strings"
	"testing"

	"cdc/internal/models"
)

func TestInfoPages(t *testing.T) {
	s, _ := newTestServer(t)
	c, ts := newClient(t, s)

	cases := []struct {
		path string
		want string
	}{
		{"/bienvenida", "cómo participar"},
		{"/faq", "preguntas frecuentes"},
		{"/reglas", "Respeto"},
		{"/soporte", "contacto"},
		{"/acerca", "cómo está hecho"},
		{"/legal", "privacidad"},
		{"/noticias", "beta abierta"},
		{"/blog", "tablón retro"},
	}
	for _, tc := range cases {
		t.Run(tc.path, func(t *testing.T) {
			res, err := c.Get(ts + tc.path)
			if err != nil {
				t.Fatal(err)
			}
			body, _ := io.ReadAll(res.Body)
			res.Body.Close()
			if res.StatusCode != stdhttp.StatusOK {
				t.Errorf("status=%d", res.StatusCode)
			}
			if !strings.Contains(string(body), tc.want) {
				t.Errorf("debería contener %q", tc.want)
			}
		})
	}
}

func TestFooterLinks(t *testing.T) {
	s, _ := newTestServer(t)
	c, ts := newClient(t, s)
	res, err := c.Get(ts + "/")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	for _, link := range []string{"/bienvenida", "/faq", "/reglas", "/soporte", "/acerca", "/legal", "/noticias", "/blog"} {
		if !strings.Contains(string(body), `href="`+link+`"`) {
			t.Errorf("el footer debería enlazar %s", link)
		}
	}
	if !strings.Contains(string(body), "todos los derechos reservados") {
		t.Error("el footer debería tener el copyright")
	}
}

func TestRecentCookie(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	au := seedUser(t, gdb, "autor")
	first := seedPost(t, gdb, au, "short", "", "primero visto", 2, 0)
	second := seedPost(t, gdb, au, "short", "", "segundo visto", 1, 0)

	res, err := c.Get(ts + "/posts/" + itoa(first))
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if !hasRecentCookie(res, first) {
		t.Fatal("ver un post debería setear la cookie de recientes")
	}

	res, err = c.Get(ts + "/posts/" + itoa(second))
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if !hasRecentCookie(res, second) {
		t.Fatal("la cookie debería actualizarse con el último post")
	}

	res, err = c.Get(ts + "/")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	html := string(body)
	if !strings.Contains(html, "último visitado") {
		t.Fatal("el rail debería mostrar último visitado")
	}
	if strings.Index(html, "segundo visto") > strings.Index(html, "primero visto") {
		t.Fatal("el más reciente debería ir primero")
	}
}

func hasRecentCookie(res *stdhttp.Response, id uint) bool {
	for _, ck := range res.Cookies() {
		if ck.Name == "cdc_recent" && strings.Contains(ck.Value, itoa(id)) {
			return true
		}
	}
	return false
}

func TestRecentCookieCap(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	au := seedUser(t, gdb, "autor")
	ids := make([]uint, 0, 6)
	for i := 0; i < 6; i++ {
		ids = append(ids, seedPost(t, gdb, au, "short", "", "post reciente", i, 0))
	}
	var recent string
	for _, id := range ids {
		res, err := c.Get(ts + "/posts/" + itoa(id))
		if err != nil {
			t.Fatal(err)
		}
		for _, ck := range res.Cookies() {
			if ck.Name == "cdc_recent" {
				recent = ck.Value
			}
		}
		res.Body.Close()
	}
	if count := strings.Count(recent, "-") + 1; count != 5 {
		t.Fatalf("la cookie debería guardar 5 posts, guardó %d (%q)", count, recent)
	}
}

func TestSidebarRoles(t *testing.T) {
	s, gdb := newTestServer(t)

	c, ts := newClient(t, s)
	res, err := c.Get(ts + "/")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if !strings.Contains(string(body), "únete a cdc") {
		t.Fatal("el rail anónimo debería invitar a unirse")
	}

	gdb.Create(&models.User{Username: "yo", PasswordHash: mustHash(t, "clave12345"), CreatedAt: models.Now()})
	c2, ts2 := newClient(t, s)
	loginAs(t, c2, ts2, "yo", "clave12345")
	res, err = c2.Get(ts2 + "/")
	if err != nil {
		t.Fatal(err)
	}
	body, _ = io.ReadAll(res.Body)
	res.Body.Close()
	html := string(body)
	if !strings.Contains(html, "mi perfil") || !strings.Contains(html, "siguiendo") {
		t.Fatal("el rail logueado debería mostrar el perfil y siguiendo")
	}
	if strings.Contains(html, "únete a cdc") {
		t.Fatal("logueado no debería ver la tarjeta de unirse")
	}
}
