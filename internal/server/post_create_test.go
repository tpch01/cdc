package server_test

import (
	"io"
	stdhttp "net/http"
	"net/url"
	"strings"
	"testing"

	"cdc/internal/models"
)

func usermodel(t *testing.T, user, pass string) *models.User {
	t.Helper()
	return &models.User{Username: user, PasswordHash: mustHash(t, pass), CreatedAt: models.Now()}
}

func publishForm(t *testing.T, c *stdhttp.Client, ts, token string, vals url.Values) (*stdhttp.Response, []byte) {
	t.Helper()
	vals["csrf"] = []string{token}
	res, err := c.PostForm(ts+"/posts", vals)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	return res, body
}

func TestPublishWithoutCommunityRejected(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	mustRegister(t, c, ts, "autor", "clave12345")
	token := homeCSRF(t, c, ts)

	res, body := publishForm(t, c, ts, token, url.Values{
		"kind": {"short"}, "content": {"hola mundo corto"},
	})
	if res.StatusCode != stdhttp.StatusUnprocessableEntity {
		t.Fatalf("publicar sin comunidad debería dar 422, status=%d body=%.200s", res.StatusCode, body)
	}
	var n int64
	if err := gdb.Model(&models.Post{}).Count(&n).Error; err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("no debería crear posts sin comunidad, hay %d", n)
	}
}

func TestPublishLongPostRedirectsToDetail(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	gdb.Create(usermodel(t, "autor2", "clave12345"))
	token := loginAs(t, c, ts, "autor2", "clave12345")
	com := models.Community{Slug: "juegos", Name: "Juegos", CreatedAt: models.Now()}
	if err := gdb.Create(&com).Error; err != nil {
		t.Fatal(err)
	}

	res, _ := publishForm(t, c, ts, token, url.Values{
		"kind": {"long"}, "title": {"Mi post largo"}, "content": {strings.Repeat("a", 50)},
		"community_id": {itoa(com.ID)},
	})
	if res.StatusCode != stdhttp.StatusSeeOther {
		t.Fatalf("long: se esperaba 303, status=%d", res.StatusCode)
	}
	loc := res.Header.Get("Location")
	if !strings.HasPrefix(loc, "/posts/") {
		t.Fatalf("long: se esperaba redirect a /posts/{id}, loc=%q", loc)
	}
}

func TestPublishValidation(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	gdb.Create(usermodel(t, "autor3", "clave12345"))
	token := loginAs(t, c, ts, "autor3", "clave12345")
	com := models.Community{Slug: "juegos", Name: "Juegos", CreatedAt: models.Now()}
	if err := gdb.Create(&com).Error; err != nil {
		t.Fatal(err)
	}
	cid := itoa(com.ID)

	cases := []struct {
		name string
		vals url.Values
	}{
		{"sin comunidad", url.Values{"kind": {"short"}, "content": {"x"}}},
		{"short vacío", url.Values{"kind": {"short"}, "content": {""}, "community_id": {cid}}},
		{"short muy largo", url.Values{"kind": {"short"}, "content": {strings.Repeat("x", 301)}, "community_id": {cid}}},
		{"long sin título", url.Values{"kind": {"long"}, "content": {strings.Repeat("x", 300)}, "community_id": {cid}}},
		{"long muy largo", url.Values{"kind": {"long"}, "title": {"t"}, "content": {strings.Repeat("x", 10001)}, "community_id": {cid}}},
		{"kind inválido", url.Values{"kind": {"bogus"}, "content": {"x"}, "community_id": {cid}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res, body := publishForm(t, c, ts, token, tc.vals)
			if res.StatusCode != stdhttp.StatusUnprocessableEntity {
				t.Errorf("se esperaba 422, status=%d body=%.120s", res.StatusCode, body)
			}
		})
	}
}

// Un error de validación devuelve el composer con lo tipeado: kind, título y
// contenido no se pierden.
func TestPublishErrorKeepsDraft(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	gdb.Create(usermodel(t, "autor8", "clave12345"))
	token := loginAs(t, c, ts, "autor8", "clave12345")
	com := models.Community{Slug: "juegos", Name: "Juegos", CreatedAt: models.Now()}
	if err := gdb.Create(&com).Error; err != nil {
		t.Fatal(err)
	}

	res, body := publishForm(t, c, ts, token, url.Values{
		"kind": {"long"}, "title": {"título en borrador"},
		"content": {strings.Repeat("x", 10001)}, "community_id": {itoa(com.ID)},
	})
	if res.StatusCode != stdhttp.StatusUnprocessableEntity {
		t.Fatalf("se esperaba 422, status=%d", res.StatusCode)
	}
	html := string(body)
	if !strings.Contains(html, `value="long" id="k-long" checked`) {
		t.Errorf("el 422 debería conservar el kind largo; body: %.400s", html)
	}
	if !strings.Contains(html, `value="título en borrador"`) {
		t.Errorf("el 422 debería conservar el título; body: %.400s", html)
	}
	if !strings.Contains(html, strings.Repeat("x", 10001)) {
		t.Error("el 422 debería conservar el contenido")
	}
	if !strings.Contains(html, "supera los 10.000") {
		t.Errorf("el 422 debería mostrar el motivo; body: %.400s", html)
	}
}

func TestPublishRequiresLogin(t *testing.T) {
	s, _ := newTestServer(t)
	c, ts := newClient(t, s)
	res, _ := publishForm(t, c, ts, pageCSRF(t, c, ts+"/"), url.Values{"kind": {"short"}, "content": {"x"}})
	if res.StatusCode != stdhttp.StatusUnauthorized {
		t.Fatalf("publicar sin login debería dar 401, status=%d", res.StatusCode)
	}
}

func TestPublishLongPostWithCommunity(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	gdb.Create(&models.Community{Slug: "juegos", Name: "Juegos", CreatedAt: models.Now()})
	gdb.Create(usermodel(t, "autor4", "clave12345"))
	token := loginAs(t, c, ts, "autor4", "clave12345")

	var com models.Community
	if err := gdb.Where("slug = ?", "juegos").First(&com).Error; err != nil {
		t.Fatal(err)
	}

	res, _ := publishForm(t, c, ts, token, url.Values{
		"kind": {"long"}, "title": {"En juegos"}, "content": {"contenido del post"},
		"community_id": {itoa(com.ID)},
	})
	if res.StatusCode != stdhttp.StatusSeeOther {
		t.Fatalf("se esperaba 303, status=%d", res.StatusCode)
	}
	var p models.Post
	if err := gdb.Where("title = ?", "En juegos").First(&p).Error; err != nil {
		t.Fatal(err)
	}
	if p.CommunityID == nil || *p.CommunityID != com.ID {
		t.Fatalf("community_id debería ser %d, es %v", com.ID, p.CommunityID)
	}
}

func TestPublishUnknownCommunityRejected(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	gdb.Create(usermodel(t, "autor5", "clave12345"))
	token := loginAs(t, c, ts, "autor5", "clave12345")

	res, _ := publishForm(t, c, ts, token, url.Values{
		"kind": {"long"}, "title": {"Sin comunidad"}, "content": {"contenido"},
		"community_id": {"9999"},
	})
	if res.StatusCode != stdhttp.StatusUnprocessableEntity {
		t.Fatalf("una comunidad inexistente debería dar 422, status=%d", res.StatusCode)
	}
	var n int64
	if err := gdb.Model(&models.Post{}).Count(&n).Error; err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("no debería crear el post, hay %d", n)
	}
}

func TestPublishShortPostWithCommunity(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	gdb.Create(&models.Community{Slug: "juegos", Name: "Juegos", CreatedAt: models.Now()})
	gdb.Create(usermodel(t, "autor6", "clave12345"))
	token := loginAs(t, c, ts, "autor6", "clave12345")

	var com models.Community
	if err := gdb.Where("slug = ?", "juegos").First(&com).Error; err != nil {
		t.Fatal(err)
	}

	res, _ := publishForm(t, c, ts, token, url.Values{
		"kind": {"short"}, "content": {"corto en juegos"}, "community_id": {itoa(com.ID)},
	})
	if res.StatusCode != stdhttp.StatusSeeOther || res.Header.Get("Location") != "/c/juegos" {
		t.Fatalf("short con comunidad: se esperaba 303 a /c/juegos, status=%d loc=%q", res.StatusCode, res.Header.Get("Location"))
	}
	var p models.Post
	if err := gdb.Where("content = ?", "corto en juegos").First(&p).Error; err != nil {
		t.Fatal(err)
	}
	if p.CommunityID == nil || *p.CommunityID != com.ID {
		t.Fatalf("community_id debería ser %d, es %v", com.ID, p.CommunityID)
	}
}

func TestPublishShortIgnoresTitle(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	gdb.Create(usermodel(t, "autor7", "clave12345"))
	token := loginAs(t, c, ts, "autor7", "clave12345")
	com := models.Community{Slug: "juegos", Name: "Juegos", CreatedAt: models.Now()}
	if err := gdb.Create(&com).Error; err != nil {
		t.Fatal(err)
	}

	res, _ := publishForm(t, c, ts, token, url.Values{
		"kind": {"short"}, "title": {"título colado"}, "content": {"corto sin título"},
		"community_id": {itoa(com.ID)},
	})
	if res.StatusCode != stdhttp.StatusSeeOther || res.Header.Get("Location") != "/c/juegos" {
		t.Fatalf("se esperaba 303 a /c/juegos, status=%d loc=%q", res.StatusCode, res.Header.Get("Location"))
	}
	var p models.Post
	if err := gdb.Where("content = ?", "corto sin título").First(&p).Error; err != nil {
		t.Fatal(err)
	}
	if p.Title != "" {
		t.Fatalf("un post corto no debería guardar título, tiene %q", p.Title)
	}
}
