package server_test

import (
	"fmt"
	"io"
	stdhttp "net/http"
	"strings"
	"testing"

	"gorm.io/gorm"

	"cdc/internal/models"
)

func seedUser(t *testing.T, gdb *gorm.DB, username string) uint {
	t.Helper()
	u := models.User{Username: username, PasswordHash: "x", CreatedAt: models.Now()}
	if err := gdb.Create(&u).Error; err != nil {
		t.Fatal(err)
	}
	return u.ID
}

func seedPost(t *testing.T, gdb *gorm.DB, author uint, kind models.PostKind, title, content string, agoHours int, points int) uint {
	t.Helper()
	created := models.Now() - int64(agoHours)*3600
	p := models.Post{
		AuthorID: author, Kind: kind, Title: title, Content: content,
		Points: points, LastCommentAt: created, CreatedAt: created,
	}
	if err := gdb.Create(&p).Error; err != nil {
		t.Fatal(err)
	}
	return p.ID
}

func TestFeedRecientesOrderAndPagination(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	au := seedUser(t, gdb, "autor")

	for i := 0; i < 22; i++ {
		seedPost(t, gdb, au, "short", "", fmt.Sprintf("post %02d", i), 22-i, 0)
	}

	res, err := c.Get(ts + "/?tab=recientes")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	page1 := string(body)

	if !strings.Contains(page1, "post 21") || strings.Contains(page1, "post 00") {
		t.Fatal("la primera página debería empezar por el más reciente (post 21) y no contener el más viejo")
	}
	if !strings.Contains(page1, "pagina=2") || !strings.Contains(page1, `aria-current="page"`) {
		t.Fatal("con 22 posts debería haber paginación numerada")
	}

	res, err = c.Get(ts + "/?tab=recientes&pagina=2")
	if err != nil {
		t.Fatal(err)
	}
	body, _ = io.ReadAll(res.Body)
	res.Body.Close()
	page2 := string(body)

	if !strings.Contains(page2, "post 00") {
		t.Fatalf("la segunda página debería contener el post más viejo; body: %.200s", page2)
	}
	if strings.Contains(page2, "post 21") {
		t.Fatal("la segunda página no debería repetir posts")
	}

	res, err = c.Get(ts + "/?tab=recientes&pagina=99")
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusNotFound {
		t.Fatalf("una página fuera de rango debería dar 404, status=%d", res.StatusCode)
	}
}

func TestFeedActivosOrder(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	au := seedUser(t, gdb, "autor")

	activo := models.Post{AuthorID: au, Kind: "short", Content: "activo por comentario", LastCommentAt: models.Now(), CreatedAt: models.Now() - 48*3600}
	if err := gdb.Create(&activo).Error; err != nil {
		t.Fatal(err)
	}
	nuevo := models.Post{AuthorID: au, Kind: "short", Content: "post nuevo sin comentarios", LastCommentAt: models.Now() - 24*3600, CreatedAt: models.Now() - 24*3600}
	if err := gdb.Create(&nuevo).Error; err != nil {
		t.Fatal(err)
	}

	res, _ := c.Get(ts + "/?tab=activos")
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if strings.Index(string(body), "activo por comentario") > strings.Index(string(body), "post nuevo sin comentarios") {
		t.Fatal("activos debería ordenar por último comentario desc")
	}
}

func TestFeedDestacadosOrder(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	au := seedUser(t, gdb, "autor")
	seedPost(t, gdb, au, "short", "", "menos votado", 10, 1)
	seedPost(t, gdb, au, "short", "", "más votado", 11, 9)
	seedPost(t, gdb, au, "short", "", "medio", 12, 5)

	res, _ := c.Get(ts + "/?tab=destacados")
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if strings.Index(string(body), "más votado") > strings.Index(string(body), "menos votado") {
		t.Fatal("destacados debería ordenar por puntos desc")
	}
}

func TestFeedSiguiendoRequiresLogin(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	au := seedUser(t, gdb, "autor")
	seedPost(t, gdb, au, "short", "", "solo para seguidores", 1, 0)

	res, _ := c.Get(ts + "/?tab=siguiendo")
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if strings.Contains(string(body), "solo para seguidores") {
		t.Fatal("sin login, el tab siguiendo no debería mostrar posts")
	}
	if !strings.Contains(string(body), "registrate") {
		t.Fatal("sin login debería invitar a registrarse")
	}
}

func TestFeedSiguiendoMuestraSeguidos(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)

	gdb.Create(&models.User{Username: "visto", PasswordHash: mustHash(t, "clave12345"), CreatedAt: models.Now()})
	gdb.Create(&models.User{Username: "seguido", PasswordHash: "x", CreatedAt: models.Now()})
	gdb.Create(&models.User{Username: "ajeno", PasswordHash: "x", CreatedAt: models.Now()})

	loginAs(t, c, ts, "visto", "clave12345")

	var u, seg, aje models.User
	gdb.Where("username = ?", "visto").First(&u)
	gdb.Where("username = ?", "seguido").First(&seg)
	gdb.Where("username = ?", "ajeno").First(&aje)
	gdb.Create(&models.Follow{FollowerID: u.ID, FolloweeID: seg.ID, CreatedAt: models.Now()})
	seedPost(t, gdb, seg.ID, "short", "", "del seguido", 2, 0)
	seedPost(t, gdb, aje.ID, "short", "", "del ajeno", 2, 0)

	res, _ := c.Get(ts + "/?tab=siguiendo")
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if !strings.Contains(string(body), "del seguido") {
		t.Fatal("siguiendo debería mostrar posts de seguidos")
	}
	if strings.Contains(string(body), "del ajeno") {
		t.Fatal("siguiendo no debería mostrar posts de no seguidos")
	}
}

func TestFeedShowsTopCommunities(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	gdb.Create(&models.Community{Slug: "juegos", Name: "Juegos", CreatedAt: models.Now()})

	res, _ := c.Get(ts + "/")
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if !strings.Contains(string(body), "#Juegos") {
		t.Fatal("el home debería listar las comunidades en sidebar y footer")
	}
}
