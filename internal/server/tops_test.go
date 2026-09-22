package server_test

import (
	"io"
	stdhttp "net/http"
	"regexp"
	"strings"
	"testing"

	"gorm.io/gorm"

	"cdc/internal/models"
)

// seedVote crea un voto con la antigüedad indicada (en horas).
func seedVote(t *testing.T, gdb *gorm.DB, postID, userID uint, value, agoHours int) {
	t.Helper()
	v := models.Vote{
		PostID: postID, UserID: userID, Value: value,
		CreatedAt: models.Now() - int64(agoHours)*3600,
	}
	if err := gdb.Create(&v).Error; err != nil {
		t.Fatal(err)
	}
}

func TestTopsPeriodRanksByWindowVotes(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	au := seedUser(t, gdb, "autor")
	recent := seedPost(t, gdb, au, "short", "", "votado hace poco", 30, 1)
	old := seedPost(t, gdb, au, "short", "", "votado hace días", 30, 5)
	// El voto del post viejo queda fuera de la ventana del día.
	seedVote(t, gdb, old, au, 1, 48)
	seedVote(t, gdb, recent, au, 1, 1)

	res, err := c.Get(ts + "/tops?periodo=dia")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	html := string(body)
	if !strings.Contains(html, "votado hace poco") {
		t.Fatalf("tops del día debería listar el post votado dentro de la ventana; body: %.300s", html)
	}
	if strings.Contains(html, "votado hace días") {
		t.Fatal("tops del día no debería listar un post sin votos en la ventana")
	}
	if !strings.Contains(html, "@autor") {
		t.Fatal("el ranking de usuarios del período debería incluir al autor votado")
	}
}

func TestTopsTodoKeepsHistoricalOrder(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	au := seedUser(t, gdb, "autor")
	seedPost(t, gdb, au, "short", "", "el más puntudo", 30, 50)
	seedPost(t, gdb, au, "short", "", "el menos puntudo", 30, 1)

	res, err := c.Get(ts + "/tops?periodo=todo")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	html := string(body)
	if strings.Index(html, "el más puntudo") > strings.Index(html, "el menos puntudo") {
		t.Fatal("tops debería ordenar por puntos desc")
	}
	if !strings.Contains(html, "50 puntos") {
		t.Fatal("tops debería mostrar los puntos del post")
	}
}

func TestTopsSavedRanksBySavesInWindow(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	au := seedUser(t, gdb, "autor")
	otro := seedUser(t, gdb, "otro")
	p1 := seedPost(t, gdb, au, "short", "", "el más guardado", 5, 3)
	p2 := seedPost(t, gdb, au, "short", "", "guardado viejo", 5, 2)
	now := models.Now()
	for _, sp := range []models.SavedPost{
		{UserID: au, PostID: p1, CreatedAt: now - 3600},
		{UserID: otro, PostID: p1, CreatedAt: now - 2*3600},
		{UserID: otro, PostID: p2, CreatedAt: now - 48*3600},
	} {
		if err := gdb.Create(&sp).Error; err != nil {
			t.Fatal(err)
		}
	}

	res, err := c.Get(ts + "/tops?periodo=todo")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	html := string(body)
	if strings.Index(html, "el más guardado") > strings.Index(html, "guardado viejo") {
		t.Fatal("favoritos debería ordenar por cantidad de guardados desc")
	}
	if !strings.Contains(html, "★ 2") {
		t.Fatalf("favoritos debería mostrar la cantidad de guardados; body: %.400s", html)
	}

	res, err = c.Get(ts + "/tops?periodo=dia")
	if err != nil {
		t.Fatal(err)
	}
	body, _ = io.ReadAll(res.Body)
	res.Body.Close()
	if strings.Contains(string(body), "guardado viejo") {
		t.Fatal("favoritos del día no debería contar guardados fuera de la ventana")
	}
}

// Los contadores con palabra se pluralizan: "1 punto", nunca "1 puntos".
func TestTopsSingularCounts(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	au := seedUser(t, gdb, "unopunto")
	com := models.Community{Slug: "solo", Name: "Solo", CreatedAt: models.Now()}
	if err := gdb.Create(&com).Error; err != nil {
		t.Fatal(err)
	}
	id := seedPost(t, gdb, au, "long", "único post", "contenido", 1, 1)
	gdb.Model(&models.Post{}).Where("id = ?", id).Update("community_id", com.ID)

	html := getBody(t, c, ts+"/tops")
	if !regexp.MustCompile(`1 punto($|[^s])`).MatchString(html) {
		t.Error("/tops debería decir 1 punto en singular")
	}
	if !regexp.MustCompile(`1 post($|[^s])`).MatchString(html) {
		t.Error("/tops debería decir 1 post en singular")
	}
	if strings.Contains(html, "1 puntos") || strings.Contains(html, "1 posts") {
		t.Error("/tops no debería decir 1 puntos ni 1 posts")
	}
}

func TestTopsCommunitiesRankByPostsInWindow(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	au := seedUser(t, gdb, "autor")
	activa := models.Community{Slug: "activa", Name: "Activa", CreatedAt: models.Now()}
	tranquila := models.Community{Slug: "tranquila", Name: "Tranquila", CreatedAt: models.Now()}
	if err := gdb.Create(&activa).Error; err != nil {
		t.Fatal(err)
	}
	if err := gdb.Create(&tranquila).Error; err != nil {
		t.Fatal(err)
	}
	setCommunity := func(postID, communityID uint) {
		t.Helper()
		if err := gdb.Model(&models.Post{}).Where("id = ?", postID).
			Update("community_id", communityID).Error; err != nil {
			t.Fatal(err)
		}
	}
	setCommunity(seedPost(t, gdb, au, "short", "", "una", 2, 0), activa.ID)
	setCommunity(seedPost(t, gdb, au, "short", "", "dos", 3, 0), activa.ID)
	setCommunity(seedPost(t, gdb, au, "short", "", "tres", 1, 0), tranquila.ID)
	setCommunity(seedPost(t, gdb, au, "short", "", "vieja", 48, 0), tranquila.ID)

	res, err := c.Get(ts + "/tops?periodo=dia")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	html := string(body)
	if !strings.Contains(html, "#Activa") || !strings.Contains(html, "#Tranquila") {
		t.Fatalf("categorías debería listar las comunidades con posts; body: %.400s", html)
	}
	if strings.Index(html, "#Activa") > strings.Index(html, "#Tranquila") {
		t.Fatal("categorías debería ordenar por cantidad de posts del período")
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
