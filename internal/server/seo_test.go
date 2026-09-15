package server_test

import (
	"io"
	stdhttp "net/http"
	"strings"
	"testing"

	"cdc/internal/models"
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
