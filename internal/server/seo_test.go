package server_test

import (
	"io"
	stdhttp "net/http"
	"strings"
	"testing"

	"cdc/internal/models"
	app "cdc/internal/server"
)

func TestRobotsTxt(t *testing.T) {
	s, _ := newTestServer(t)
	c, ts := newClient(t, s)

	res, err := c.Get(ts + "/robots.txt")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusOK {
		t.Fatalf("robots.txt: status=%d", res.StatusCode)
	}
	if ct := res.Header.Get("Content-Type"); !strings.Contains(ct, "text/plain") {
		t.Fatalf("content-type inesperado: %q", ct)
	}
	if !strings.Contains(string(body), "Sitemap:") || !strings.Contains(string(body), "/sitemap.xml") {
		t.Fatalf("robots.txt debería apuntar al sitemap:\n%s", body)
	}
	for _, priv := range []string{"/settings", "/mensajes", "/notificaciones", "/buscar"} {
		if !strings.Contains(string(body), "Disallow: "+priv) {
			t.Errorf("robots.txt debería desindexar %s:\n%s", priv, body)
		}
	}
}

func TestSitemapXML(t *testing.T) {
	s, gdb := newTestServer(t)
	au := seedUser(t, gdb, "autor")
	id := seedPost(t, gdb, au, "short", "", "post sitemap", 1, 0)
	gdb.Create(&models.Community{Slug: "juegos", Name: "Juegos", CreatedAt: models.Now()})

	c, ts := newClient(t, s)
	res, err := c.Get(ts + "/sitemap.xml")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusOK {
		t.Fatalf("sitemap: status=%d", res.StatusCode)
	}
	if ct := res.Header.Get("Content-Type"); !strings.Contains(ct, "application/xml") {
		t.Fatalf("content-type inesperado: %q", ct)
	}
	if cc := res.Header.Get("Cache-Control"); !strings.Contains(cc, "max-age=3600") {
		t.Errorf("el sitemap debería ser cacheable: %q", cc)
	}
	for _, want := range []string{
		"<urlset", "/u/autor", "/c/juegos", "/posts/" + itoa(id),
	} {
		t.Run(want, func(t *testing.T) {
			if !strings.Contains(string(body), want) {
				t.Errorf("sitemap debería contener %q", want)
			}
		})
	}
}

// El sitemap se sirve de la caché durante una hora: dos requests seguidos no
// reconsultan la base (un post nuevo aparece recién al expirar el TTL).
func TestSitemapCached(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	au := seedUser(t, gdb, "autor")
	seedPost(t, gdb, au, "short", "", "post viejo", 1, 0)

	first := getBody(t, c, ts+"/sitemap.xml")
	if !strings.Contains(first, "/posts/") {
		t.Fatal("el sitemap debería listar posts")
	}

	segundo := seedPost(t, gdb, au, "short", "", "post nuevo", 1, 0)
	body := getBody(t, c, ts+"/sitemap.xml")
	if strings.Contains(body, "/posts/"+itoa(segundo)) {
		t.Fatal("el sitemap debería servirse de la caché hasta que expire el TTL")
	}
}

func TestSEOBaseURLConfigured(t *testing.T) {
	s, _ := newTestServerWith(t, app.Options{BaseURL: "https://cdc.example/"})
	c, ts := newClient(t, s)

	// Con CDC_BASE_URL definida, el header Host (del cliente) no manda.
	req, _ := stdhttp.NewRequest("GET", ts+"/sitemap.xml", nil)
	req.Host = "evil.example"
	res, err := c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	html := string(body)
	if !strings.Contains(html, "https://cdc.example/") {
		t.Fatalf("el sitemap debería usar CDC_BASE_URL; body: %.300s", html)
	}
	if strings.Contains(html, "evil.example") {
		t.Fatal("el sitemap no debería depender del header Host")
	}

	res, err = c.Get(ts + "/robots.txt")
	if err != nil {
		t.Fatal(err)
	}
	robots, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if !strings.Contains(string(robots), "https://cdc.example/sitemap.xml") {
		t.Fatalf("robots.txt debería usar CDC_BASE_URL:\n%s", robots)
	}
}

func TestPostMetaTags(t *testing.T) {
	s, gdb := newTestServer(t)
	au := seedUser(t, gdb, "metaautor")
	id := seedPost(t, gdb, au, "long", "Título meta", "contenido para la meta descripción", 1, 0)

	c, ts := newClient(t, s)
	res, err := c.Get(ts + "/posts/" + itoa(id))
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	html := string(body)
	if !strings.Contains(html, `property="og:type" content="article"`) {
		t.Error("el post debería declarar og:type article")
	}
	if !strings.Contains(html, `name="description" content="contenido para la meta descripción`) {
		t.Error("el post debería tener meta description con el contenido")
	}
}
