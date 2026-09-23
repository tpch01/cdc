package server_test

import (
	"fmt"
	"io"
	stdhttp "net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"gorm.io/gorm"

	"cdc/internal/models"
)

func seedCommunity(t *testing.T, gdb *gorm.DB, slug, name, desc string) models.Community {
	t.Helper()
	com := models.Community{Slug: slug, Name: name, Description: desc, CreatedAt: models.Now()}
	if err := gdb.Create(&com).Error; err != nil {
		t.Fatal(err)
	}
	return com
}

// seedCommunityVisit carga las visitas de hoy para la comunidad.
func seedCommunityVisit(t *testing.T, gdb *gorm.DB, communityID uint, visits int64) {
	t.Helper()
	if err := gdb.Create(&models.CommunityVisit{
		CommunityID: communityID, Day: time.Now().Format("2006-01-02"), Visits: visits,
	}).Error; err != nil {
		t.Fatal(err)
	}
}

func TestCommunitiesGridTabs(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	au := seedUser(t, gdb, "autor")
	arte := seedCommunity(t, gdb, "arte", "Arte", "Píxeles, pinceles y cartón.")
	juegos := seedCommunity(t, gdb, "juegos", "Juegos", "Arcade y consolas.")
	seedCommunity(t, gdb, "tecla", "Tecla", "")
	seedCommunityVisit(t, gdb, juegos.ID, 9)
	seedCommunityVisit(t, gdb, arte.ID, 3)
	// Actividad: Arte tiene el último comentario más nuevo.
	viejo := seedPost(t, gdb, au, "long", "post viejo", "contenido", 40, 0)
	gdb.Model(&models.Post{}).Where("id = ?", viejo).
		Updates(map[string]any{"community_id": juegos.ID, "last_comment_at": models.Now() - 40*3600})
	nuevo := seedPost(t, gdb, au, "long", "post nuevo", "contenido", 2, 0)
	gdb.Model(&models.Post{}).Where("id = ?", nuevo).
		Updates(map[string]any{"community_id": arte.ID, "last_comment_at": models.Now() - 2*3600})

	html := getBody(t, c, ts+"/comunidades")
	for _, want := range []string{
		`aria-current="page" class="tab tab-active">todos`,
		"community-grid", "community-card",
		"#Arte", "Píxeles, pinceles y cartón.",
		"9 visitas esta semana", "3 visitas esta semana", "0 visitas esta semana",
		"posts: 1",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("todos debería mostrar %q", want)
		}
	}
	if strings.Index(html, "#Arte") > strings.Index(html, "#Juegos") {
		t.Error("todos debería ordenar por nombre")
	}

	pop := getBody(t, c, ts+"/comunidades?tab=popular")
	if !strings.Contains(pop, `aria-current="page" class="tab tab-active">popular`) {
		t.Error("popular debería marcar su tab")
	}
	if strings.Index(pop, "#Juegos") > strings.Index(pop, "#Arte") {
		t.Error("popular debería ordenar por visitas semanales desc")
	}

	rec := getBody(t, c, ts+"/comunidades?tab=recomendadas")
	if !strings.Contains(rec, `aria-current="page" class="tab tab-active">recomendadas`) {
		t.Error("recomendadas debería marcar su tab")
	}
	if main := rec[:strings.Index(rec, "<aside")]; strings.Contains(main, "#Tecla") {
		t.Error("recomendadas no debería listar comunidades sin posts")
	}
	if strings.Index(rec, "#Arte") > strings.Index(rec, "#Juegos") {
		t.Error("recomendadas debería ordenar por actividad reciente")
	}
}

// Cada vista de /c/{slug} suma una visita del día al contador agregado.
func TestCommunityVisitCounter(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	com := seedCommunity(t, gdb, "arte", "Arte", "")

	for i := 0; i < 2; i++ {
		res, err := c.Get(ts + "/c/arte")
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
	}
	var v models.CommunityVisit
	if err := gdb.Where("community_id = ?", com.ID).First(&v).Error; err != nil {
		t.Fatal(err)
	}
	if v.Visits != 2 {
		t.Fatalf("el contador debería tener 2 visitas, tiene %d", v.Visits)
	}
	if html := getBody(t, c, ts+"/comunidades?tab=popular"); !strings.Contains(html, "2 visitas esta semana") {
		t.Error("la tarjeta debería mostrar las visitas de la semana")
	}

	// Una página fuera de rango y un error de publicación no suman visitas.
	res, err := c.Get(ts + "/c/arte?pagina=99")
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusNotFound {
		t.Fatalf("pagina=99 debería dar 404, status=%d", res.StatusCode)
	}
	gdb.Create(&models.User{Username: "autora", PasswordHash: mustHash(t, "clave12345"), CreatedAt: models.Now()})
	token := loginAs(t, c, ts, "autora", "clave12345")
	res, err = c.PostForm(ts+"/posts", url.Values{
		"kind": {"short"}, "content": {""}, "community_id": {itoa(com.ID)}, "csrf": {token},
	})
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusUnprocessableEntity {
		t.Fatalf("publicar vacío debería dar 422, status=%d", res.StatusCode)
	}
	if err := gdb.Where("community_id = ?", com.ID).First(&v).Error; err != nil {
		t.Fatal(err)
	}
	if v.Visits != 2 {
		t.Fatalf("los errores no deberían sumar visitas, hay %d", v.Visits)
	}
}

// La grilla pagina por tab y la cabecera muestra el total, no la página.
func TestCommunitiesPaginates(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	for i := 1; i <= 21; i++ {
		seedCommunity(t, gdb, fmt.Sprintf("comunidad-%02d", i), fmt.Sprintf("Comunidad %02d", i), "")
	}

	page1 := getBody(t, c, ts+"/comunidades")
	if !strings.Contains(page1, "21 comunidades") {
		t.Fatalf("la cabecera debería mostrar el total; body: %.400s", page1)
	}
	if !strings.Contains(page1, `href="/comunidades?tab=todos&amp;pagina=2"`) {
		t.Fatalf("la grilla debería enlazar a la página 2; body: %.400s", page1)
	}
	if !strings.Contains(page1, "#Comunidad 01") || strings.Contains(page1, "#Comunidad 21") {
		t.Fatalf("la página 1 debería traer las primeras 20 por nombre; body: %.400s", page1)
	}

	page2 := getBody(t, c, ts+"/comunidades?pagina=2")
	if !strings.Contains(page2, "#Comunidad 21") {
		t.Fatalf("la página 2 debería traer la última; body: %.400s", page2)
	}
}

func TestCreateCommunity(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	if err := gdb.Create(&models.User{
		Username: "fundador", PasswordHash: mustHash(t, "clave12345"), CreatedAt: models.Now(),
	}).Error; err != nil {
		t.Fatal(err)
	}
	csrf := loginAs(t, c, ts, "fundador", "clave12345")

	res, err := c.Get(ts + "/comunidades")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if !strings.Contains(string(body), `action="/comunidades"`) || !strings.Contains(string(body), "crear comunidad") {
		t.Fatal("el formulario de crear comunidad debería estar en /comunidades")
	}

	res, err = c.PostForm(ts+"/comunidades", url.Values{
		"name":        {"Tecnología Retro"},
		"description": {"Píxeles y módems."},
		"csrf":        {csrf},
	})
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusSeeOther {
		t.Fatalf("crear comunidad: status=%d", res.StatusCode)
	}
	if loc := res.Header.Get("Location"); loc != "/c/tecnologia-retro" {
		t.Fatalf("location=%q, se esperaba /c/tecnologia-retro", loc)
	}
	var com models.Community
	if err := gdb.Where("slug = ?", "tecnologia-retro").First(&com).Error; err != nil {
		t.Fatalf("la comunidad debería existir: %v", err)
	}
	if com.Name != "Tecnología Retro" || com.Description != "Píxeles y módems." {
		t.Fatalf("datos inesperados: %+v", com)
	}
}

func TestCreateCommunityDuplicateGetsSuffix(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	if err := gdb.Create(&models.User{
		Username: "fundador", PasswordHash: mustHash(t, "clave12345"), CreatedAt: models.Now(),
	}).Error; err != nil {
		t.Fatal(err)
	}
	csrf := loginAs(t, c, ts, "fundador", "clave12345")

	post := func(name string) string {
		t.Helper()
		res, err := c.PostForm(ts+"/comunidades", url.Values{"name": {name}, "csrf": {csrf}})
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != stdhttp.StatusSeeOther {
			t.Fatalf("crear %q: status=%d", name, res.StatusCode)
		}
		return res.Header.Get("Location")
	}
	if loc := post("Juegos"); loc != "/c/juegos" {
		t.Fatalf("primer slug: %q", loc)
	}
	if loc := post("juegos"); loc != "/c/juegos-2" {
		t.Fatalf("el slug duplicado debería llevar sufijo: %q", loc)
	}
}

func TestCreateCommunityValidation(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	if err := gdb.Create(&models.User{
		Username: "fundador", PasswordHash: mustHash(t, "clave12345"), CreatedAt: models.Now(),
	}).Error; err != nil {
		t.Fatal(err)
	}
	csrf := loginAs(t, c, ts, "fundador", "clave12345")

	cases := []struct{ name, desc, wantErr string }{
		{"ab", "", "al menos 3 caracteres"},
		{"!!!", "", "letras o números"},
		{"comunidad válida", strings.Repeat("x", 201), "200 caracteres"},
	}
	for _, tc := range cases {
		res, err := c.PostForm(ts+"/comunidades", url.Values{
			"name": {tc.name}, "description": {tc.desc}, "csrf": {csrf},
		})
		if err != nil {
			t.Fatal(err)
		}
		body, _ := io.ReadAll(res.Body)
		res.Body.Close()
		if res.StatusCode != stdhttp.StatusUnprocessableEntity {
			t.Fatalf("%q: status=%d", tc.name, res.StatusCode)
		}
		if !strings.Contains(string(body), tc.wantErr) {
			t.Fatalf("%q: falta el error %q; body: %.400s", tc.name, tc.wantErr, body)
		}
	}
	var n int64
	if err := gdb.Model(&models.Community{}).Count(&n).Error; err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("no debería crearse ninguna comunidad inválida; hay %d", n)
	}
}

func TestCreateCommunityRequiresLogin(t *testing.T) {
	s, _ := newTestServer(t)
	c, ts := newClient(t, s)
	res, err := c.PostForm(ts+"/comunidades", withCSRF(t, c, ts, url.Values{"name": {"juegos"}}))
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusUnauthorized {
		t.Fatalf("crear sin sesión debería dar 401, status=%d", res.StatusCode)
	}
}

func TestCreateCommunityCSRF(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	if err := gdb.Create(&models.User{
		Username: "fundador", PasswordHash: mustHash(t, "clave12345"), CreatedAt: models.Now(),
	}).Error; err != nil {
		t.Fatal(err)
	}
	loginAs(t, c, ts, "fundador", "clave12345")

	res, err := c.PostForm(ts+"/comunidades", url.Values{"name": {"juegos"}})
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusForbidden {
		t.Fatalf("crear sin csrf debería dar 403, status=%d", res.StatusCode)
	}
}

func TestCreateCommunityRateLimit(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	if err := gdb.Create(&models.User{
		Username: "fundador", PasswordHash: mustHash(t, "clave12345"), CreatedAt: models.Now(),
	}).Error; err != nil {
		t.Fatal(err)
	}
	csrf := loginAs(t, c, ts, "fundador", "clave12345")

	for i := 0; i < 5; i++ {
		res, err := c.PostForm(ts+"/comunidades", url.Values{
			"name": {"comunidad " + strings.Repeat("x", i+1)}, "csrf": {csrf},
		})
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != stdhttp.StatusSeeOther {
			t.Fatalf("creación %d: status=%d", i+1, res.StatusCode)
		}
	}
	res, err := c.PostForm(ts+"/comunidades", url.Values{"name": {"una más"}, "csrf": {csrf}})
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusTooManyRequests {
		t.Fatalf("la sexta creación debería dar 429, status=%d", res.StatusCode)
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
