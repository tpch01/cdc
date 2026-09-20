package server_test

import (
	"io"
	stdhttp "net/http"
	"strconv"
	"strings"
	"testing"

	"cdc/internal/models"
)

func TestCommunityPage(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	au := seedUser(t, gdb, "autor")
	com := models.Community{Slug: "juegos", Name: "Juegos", Description: "Todo sobre juegos.", CreatedAt: models.Now()}
	if err := gdb.Create(&com).Error; err != nil {
		t.Fatal(err)
	}
	seedPost(t, gdb, au, "long", "En comunidad", "post de comunidad", 1, 0)
	var p models.Post
	gdb.Where("title = ?", "En comunidad").First(&p)
	gdb.Model(&p).Update("community_id", com.ID)
	seedPost(t, gdb, au, "short", "", "no entra a la comunidad", 1, 0)

	res, _ := c.Get(ts + "/c/juegos")
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusOK {
		t.Fatalf("comunidad: status=%d", res.StatusCode)
	}
	if !strings.Contains(string(body), "#Juegos") || !strings.Contains(string(body), "En comunidad") {
		t.Fatal("la comunidad debería mostrar su nombre y sus posts")
	}
	if strings.Contains(string(body), "no entra a la comunidad") {
		t.Fatal("un post sin comunidad no debería aparecer en el board")
	}
}

func TestCommunityUnknown(t *testing.T) {
	s, _ := newTestServer(t)
	c, ts := newClient(t, s)
	res, _ := c.Get(ts + "/c/noexiste")
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusNotFound {
		t.Fatalf("comunidad inexistente debería dar 404, status=%d", res.StatusCode)
	}
}

func TestCommunityPageLoggedInShowsComposerAndRails(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	au := seedUser(t, gdb, "autor")
	com := models.Community{Slug: "arte", Name: "Arte", Description: "Galeria.", CreatedAt: models.Now()}
	if err := gdb.Create(&com).Error; err != nil {
		t.Fatal(err)
	}
	id := seedPost(t, gdb, au, "short", "", "obra de arte", 5, 0)
	gdb.Model(&models.Post{}).Where("id = ?", id).Update("community_id", com.ID)

	gdb.Create(&models.User{Username: "miembro", PasswordHash: mustHash(t, "clave12345"), CreatedAt: models.Now()})
	loginAs(t, c, ts, "miembro", "clave12345")

	res, _ := c.Get(ts + "/c/arte")
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusOK {
		t.Fatalf("comunidad logueada: status=%d", res.StatusCode)
	}
	html := string(body)
	if !strings.Contains(html, `action="/posts"`) {
		t.Fatal("la comunidad debería mostrar el compositor")
	}
	if !strings.Contains(html, `name="community_id" value="`+itoa(com.ID)+`"`) {
		t.Fatal("el compositor debería fijar la comunidad")
	}
	if !strings.Contains(html, "top del board") || !strings.Contains(html, "@autor") {
		t.Fatal("el rail derecho debería mostrar el top del board")
	}
	if !strings.Contains(html, "mi perfil") {
		t.Fatal("el rail izquierdo debería mostrar datos del usuario")
	}
}

func TestCommunityCatalogPagerKeepsVista(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	au := seedUser(t, gdb, "autor")
	com := models.Community{Slug: "juegos", Name: "Juegos", Description: "Todo sobre juegos.", CreatedAt: models.Now()}
	if err := gdb.Create(&com).Error; err != nil {
		t.Fatal(err)
	}
	// 21 posts => dos páginas en el catálogo.
	for i := 0; i < 21; i++ {
		id := seedPost(t, gdb, au, "long", "post "+strconv.Itoa(i), "contenido", 1, 0)
		gdb.Model(&models.Post{}).Where("id = ?", id).Update("community_id", com.ID)
	}

	res, _ := c.Get(ts + "/c/juegos?vista=catalogo")
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusOK {
		t.Fatalf("catálogo: status=%d", res.StatusCode)
	}
	if !strings.Contains(string(body), "vista=catalogo&amp;pagina=2") {
		t.Fatalf("el pager del catálogo debería conservar vista=catalogo; body: %.400s", body)
	}
}
