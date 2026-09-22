package server_test

import (
	"io"
	stdhttp "net/http"
	"strings"
	"testing"

	"cdc/internal/models"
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

func TestTopsPage(t *testing.T) {
	s, gdb := newTestServer(t)
	au := seedUser(t, gdb, "topautor")
	seedPost(t, gdb, au, "short", "", "el más puntudo", 1, 50)
	seedPost(t, gdb, au, "short", "", "el menos puntudo", 2, 1)

	c, ts := newClient(t, s)
	res, err := c.Get(ts + "/tops")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusOK {
		t.Fatalf("tops: status=%d", res.StatusCode)
	}
	html := string(body)
	if !strings.Contains(html, "el más puntudo") || !strings.Contains(html, "@topautor") {
		t.Fatal("tops debería listar posts y usuarios")
	}
	if strings.Index(html, "el más puntudo") > strings.Index(html, "el menos puntudo") {
		t.Fatal("tops debería ordenar por puntos desc")
	}
	for _, want := range []string{`href="/tops?periodo=semana"`, "estadísticas", "top usuarios"} {
		if !strings.Contains(html, want) {
			t.Fatalf("tops debería mostrar %q (período + rail del sitio); body: %.300s", want, html)
		}
	}
}

func TestCommunitiesPage(t *testing.T) {
	s, gdb := newTestServer(t)
	au := seedUser(t, gdb, "autor")
	com := models.Community{Slug: "juegos", Name: "Juegos", Description: "Arcade y consolas.", CreatedAt: models.Now()}
	if err := gdb.Create(&com).Error; err != nil {
		t.Fatal(err)
	}
	seedPost(t, gdb, au, "long", "hilo de juegos", "contenido", 1, 0)
	var post models.Post
	gdb.First(&post)
	gdb.Model(&post).Update("community_id", com.ID)

	c, ts := newClient(t, s)
	res, err := c.Get(ts + "/comunidades")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusOK {
		t.Fatalf("comunidades: status=%d", res.StatusCode)
	}
	html := string(body)
	if !strings.Contains(html, "#Juegos") || !strings.Contains(html, "Arcade y consolas.") {
		t.Fatal("comunidades debería listar nombre y descripción")
	}
	if !strings.Contains(html, "posts: 1") {
		t.Fatal("comunidades debería mostrar el contador de posts")
	}
}

func TestCommunityCatalogView(t *testing.T) {
	s, gdb := newTestServer(t)
	au := seedUser(t, gdb, "autor")
	com := models.Community{Slug: "arte", Name: "Arte", CreatedAt: models.Now()}
	gdb.Create(&com)
	id := seedPost(t, gdb, au, "long", "hilo de arte", "contenido", 1, 0)
	gdb.Model(&models.Post{}).Where("id = ?", id).Update("community_id", com.ID)

	c, ts := newClient(t, s)
	res, err := c.Get(ts + "/c/arte?vista=catalogo")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusOK {
		t.Fatalf("catálogo: status=%d", res.StatusCode)
	}
	html := string(body)
	if !strings.Contains(html, "catalog-grid") || !strings.Contains(html, "catalog-item") {
		t.Fatal("la vista catálogo debería usar la grilla de portadas")
	}
	if !strings.Contains(html, "hilo de arte") {
		t.Fatal("el catálogo debería mostrar los hilos")
	}
}

func TestPresenceUpdatesLastSeen(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	gdb.Create(&models.User{Username: "presente", PasswordHash: mustHash(t, "clave12345"), CreatedAt: models.Now()})
	loginAs(t, c, ts, "presente", "clave12345")

	var u models.User
	if err := gdb.Where("username = ?", "presente").First(&u).Error; err != nil {
		t.Fatal(err)
	}
	if u.LastSeen == 0 {
		t.Fatal("last_seen debería actualizarse con la sesión activa")
	}

	res, _ := c.Get(ts + "/")
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if !strings.Contains(string(body), "online") {
		t.Fatal("el sidebar debería mostrar estadísticas con online")
	}
}
