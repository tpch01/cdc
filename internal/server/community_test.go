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
	if !strings.Contains(html, "top de la comunidad") || !strings.Contains(html, "@autor") {
		t.Fatal("el rail derecho debería mostrar el top de la comunidad")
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

func TestCommunityFollowToggle(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	com := models.Community{Slug: "juegos", Name: "Juegos", CreatedAt: models.Now()}
	if err := gdb.Create(&com).Error; err != nil {
		t.Fatal(err)
	}
	gdb.Create(&models.User{Username: "fansite", PasswordHash: mustHash(t, "clave12345"), CreatedAt: models.Now()})
	token := loginAs(t, c, ts, "fansite", "clave12345")

	post := func() (int, string) {
		req, _ := stdhttp.NewRequest("POST", ts+"/c/juegos/follow", strings.NewReader("csrf="+token))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		res, err := c.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		body, _ := io.ReadAll(res.Body)
		res.Body.Close()
		return res.StatusCode, string(body)
	}

	st, body := post()
	if st != stdhttp.StatusOK || !strings.Contains(body, "siguiendo") {
		t.Fatalf("seguir comunidad: status=%d body=%.200s", st, body)
	}
	var n int64
	gdb.Model(&models.CommunityFollow{}).
		Where("user_id = ? AND community_id = ?", mustUserID(t, gdb, "fansite"), com.ID).Count(&n)
	if n != 1 {
		t.Fatalf("community_follows debería tener 1 fila, tiene %d", n)
	}

	st, body = post()
	if st != stdhttp.StatusOK || !strings.Contains(body, "+ seguir") {
		t.Fatalf("dejar de seguir comunidad: status=%d body=%.200s", st, body)
	}
	gdb.Model(&models.CommunityFollow{}).
		Where("user_id = ? AND community_id = ?", mustUserID(t, gdb, "fansite"), com.ID).Count(&n)
	if n != 0 {
		t.Fatalf("el follow de comunidad debería haberse borrado, hay %d", n)
	}
}

func TestCommunityFollowRequiresLogin(t *testing.T) {
	s, _ := newTestServer(t)
	c, ts := newClient(t, s)
	res, err := c.PostForm(ts+"/c/juegos/follow", withCSRF(t, c, ts, nil))
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusUnauthorized {
		t.Fatalf("seguir comunidad sin login debería dar 401, status=%d", res.StatusCode)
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
