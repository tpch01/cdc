package server_test

import (
	"io"
	stdhttp "net/http"
	"net/url"
	"strings"
	"testing"

	"cdc/internal/models"
)

func TestCommunitiesPageTabs(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	au := seedUser(t, gdb, "autor")
	com := models.Community{Slug: "juegos", Name: "Juegos", Description: "Arcade y consolas.", CreatedAt: models.Now()}
	if err := gdb.Create(&com).Error; err != nil {
		t.Fatal(err)
	}
	id := seedPost(t, gdb, au, "long", "hilo de juegos", "contenido", 1, 0)
	if err := gdb.Model(&models.Post{}).Where("id = ?", id).
		Update("community_id", com.ID).Error; err != nil {
		t.Fatal(err)
	}
	if err := gdb.Create(&models.Comment{
		PostID: id, AuthorID: au, Content: "la primera respuesta", CreatedAt: models.Now(),
	}).Error; err != nil {
		t.Fatal(err)
	}

	directorio := getBody(t, c, ts+"/comunidades")
	for _, want := range []string{
		`aria-current="page" class="tab tab-active">directorio`,
		"crear comunidad", "todas las comunidades", "Arcade y consolas.", "posts: 1",
		"destacadas", "recientes", "estadísticas", "top usuarios",
	} {
		if !strings.Contains(directorio, want) {
			t.Errorf("el directorio debería mostrar %q", want)
		}
	}
	if strings.Contains(directorio, "últimos posts") || strings.Contains(directorio, "la primera respuesta") {
		t.Error("el directorio no debería listar la actividad")
	}
	if !strings.Contains(directorio, `id="crear"`) || !strings.Contains(directorio, "entrá") {
		t.Fatal("el bloque de crear comunidad debería estar en el main, con invitación para anónimos")
	}

	actividad := getBody(t, c, ts+"/comunidades?tab=actividad")
	for _, want := range []string{
		`aria-current="page" class="tab tab-active">actividad`,
		"últimos posts", "hilo de juegos", "últimos comentarios", "la primera respuesta",
		"destacadas", "recientes", "estadísticas", "top usuarios",
	} {
		if !strings.Contains(actividad, want) {
			t.Errorf("la actividad debería mostrar %q", want)
		}
	}
	if strings.Contains(actividad, "todas las comunidades") || strings.Contains(actividad, `id="crear"`) {
		t.Error("la actividad no debería mostrar el directorio ni el formulario de crear")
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
	if !strings.Contains(string(body), `action="/comunidades"`) || !strings.Contains(string(body), `id="crear"`) {
		t.Fatal("el formulario de crear comunidad debería estar en el main de /comunidades")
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
	res, err := c.PostForm(ts+"/comunidades", url.Values{"name": {"juegos"}})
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
