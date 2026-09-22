package server_test

import (
	stdhttp "net/http"
	"regexp"
	"strings"
	"testing"

	"gorm.io/gorm"

	"cdc/internal/models"
)

// seedComments crea n comentarios en el post (para el orden de "mejores").
func seedComments(t *testing.T, gdb *gorm.DB, postID, authorID uint, n int) {
	t.Helper()
	for i := 0; i < n; i++ {
		if err := gdb.Create(&models.Comment{
			PostID: postID, AuthorID: authorID, Content: "comentario", CreatedAt: models.Now(),
		}).Error; err != nil {
			t.Fatal(err)
		}
	}
}

func TestPopularRecientesOrderAndPagination(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	au := seedUser(t, gdb, "autor")
	for i := 0; i < 21; i++ {
		seedPost(t, gdb, au, "short", "", "post "+string(rune('a'+i)), i, 0)
	}

	page1 := getBody(t, c, ts+"/popular?tab=recientes")
	if !strings.Contains(page1, "post a") || strings.Contains(page1, "post u") {
		t.Fatal("la primera página debería traer los posts más nuevos")
	}
	if !strings.Contains(page1, "pagina=2") {
		t.Fatal("recientes debería paginar")
	}

	page2 := getBody(t, c, ts+"/popular?tab=recientes&pagina=2")
	if !strings.Contains(page2, "post u") {
		t.Fatal("la segunda página debería traer el post más viejo")
	}
	if !strings.Contains(page2, `class="rank-num">21<`) {
		t.Fatalf("la segunda página debería seguir la numeración en 21; body: %.400s", page2)
	}
}

func TestPopularPuntosOrder(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	au := seedUser(t, gdb, "autor")
	seedPost(t, gdb, au, "short", "", "el más puntudo", 2, 50)
	seedPost(t, gdb, au, "short", "", "el menos puntudo", 3, 1)
	seedPost(t, gdb, au, "short", "", "sin votos", 1, 0)

	html := getBody(t, c, ts+"/popular?tab=puntos")
	if strings.Index(html, "el más puntudo") > strings.Index(html, "el menos puntudo") {
		t.Fatal("más puntos debería ordenar por puntos desc")
	}
	if !strings.Contains(html, "50 puntos") {
		t.Fatal("más puntos debería mostrar los puntos")
	}
	if strings.Contains(html, "sin votos") {
		t.Fatal("más puntos no debería listar posts sin votos")
	}
}

func TestPopularDestacadosWindow(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	au := seedUser(t, gdb, "autor")
	seedPost(t, gdb, au, "short", "", "post de la semana", 3*24, 5)
	seedPost(t, gdb, au, "short", "", "post viejo", 10*24, 50)

	html := getBody(t, c, ts+"/popular?tab=destacados")
	if !strings.Contains(html, "post de la semana") {
		t.Fatal("destacados debería listar los posts de la última semana")
	}
	if strings.Contains(html, "post viejo") {
		t.Fatal("destacados no debería listar posts fuera de la ventana")
	}
}

func TestPopularMejoresByComments(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	au := seedUser(t, gdb, "autor")
	comentado := seedPost(t, gdb, au, "short", "", "el más comentado", 2, 1)
	seedPost(t, gdb, au, "short", "", "el menos comentado", 1, 50)
	seedComments(t, gdb, comentado, au, 2)

	html := getBody(t, c, ts+"/popular?tab=mejores")
	if strings.Index(html, "el más comentado") > strings.Index(html, "el menos comentado") {
		t.Fatal("mejores debería ordenar por cantidad de comentarios desc")
	}
	if !strings.Contains(html, "2 comentarios") {
		t.Fatal("mejores debería mostrar la cantidad de comentarios")
	}
}

func TestPopularHidesHiddenForUser(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	au := seedUser(t, gdb, "autor")
	id := seedPost(t, gdb, au, "long", "oculto a medias", "contenido", 1, 10)

	if err := gdb.Create(&models.User{
		Username: "lector", PasswordHash: mustHash(t, "clave12345"), CreatedAt: models.Now(),
	}).Error; err != nil {
		t.Fatal(err)
	}
	loginAs(t, c, ts, "lector", "clave12345")
	var lector models.User
	gdb.Where("username = ?", "lector").First(&lector)
	if err := gdb.Create(&models.HiddenPost{
		UserID: lector.ID, PostID: id, CreatedAt: models.Now(),
	}).Error; err != nil {
		t.Fatal(err)
	}

	if html := getBody(t, c, ts+"/popular?tab=puntos"); strings.Contains(html, "oculto a medias") {
		t.Fatal("un post oculto no debería aparecer en popular para ese usuario")
	}
	anon, tsAnon := newClient(t, s)
	if html := getBody(t, anon, tsAnon+"/popular?tab=puntos"); !strings.Contains(html, "oculto a medias") {
		t.Fatal("para un anónimo el post oculto sigue visible")
	}
}

// Los contadores con palabra se pluralizan: "1 punto", nunca "1 puntos".
func TestPopularSingularCounts(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	au := seedUser(t, gdb, "unopunto")
	seedPost(t, gdb, au, "short", "", "post de un punto", 1, 1)

	html := getBody(t, c, ts+"/popular")
	if !regexp.MustCompile(`1 punto($|[^s])`).MatchString(html) {
		t.Error("popular debería decir 1 punto en singular")
	}
	if strings.Contains(html, "1 puntos") {
		t.Error("popular no debería decir 1 puntos")
	}
}

func TestPopularPageTabsRailAndNav(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	au := seedUser(t, gdb, "topautor")
	seedPost(t, gdb, au, "short", "", "el más puntudo", 1, 50)

	html := getBody(t, c, ts+"/popular")
	for _, want := range []string{
		`href="/popular" class="nav-link" aria-current="page"`,
		`aria-current="page" class="tab tab-active">recientes`,
		">más puntos<", ">destacados<", ">mejores<",
		"estadísticas", "top usuarios",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("popular debería mostrar %q", want)
		}
	}
}

func TestPopularRedirectsFromTops(t *testing.T) {
	s, _ := newTestServer(t)
	c, ts := newClient(t, s)
	res, err := c.Get(ts + "/tops")
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusMovedPermanently {
		t.Fatalf("/tops debería redirigir con 301, status=%d", res.StatusCode)
	}
	if loc := res.Header.Get("Location"); loc != "/popular" {
		t.Fatalf("location=%q, se esperaba /popular", loc)
	}
}
