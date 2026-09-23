package server_test

import (
	stdhttp "net/http"
	"net/url"
	"strings"
	"testing"

	"cdc/internal/models"
)

// El autor edita su post: el formulario precarga, se guarda, queda la marca de
// editado y un tercero no puede.
func TestPostEditFlow(t *testing.T) {
	s, gdb := newTestServer(t)
	autor, ts, token, autorID := loginUser(t, s, gdb, "autor")
	com := models.Community{Slug: "juegos", Name: "Juegos", CreatedAt: models.Now()}
	if err := gdb.Create(&com).Error; err != nil {
		t.Fatal(err)
	}
	id := seedPost(t, gdb, autorID, "long", "título viejo", "contenido viejo", 1, 0)
	gdb.Model(&models.Post{}).Where("id = ?", id).Update("community_id", com.ID)

	form := getBody(t, autor, ts+"/posts/"+itoa(id)+"/edit")
	if !strings.Contains(form, "título viejo") || !strings.Contains(form, "contenido viejo") {
		t.Fatalf("el formulario debería precargar el post; body: %.400s", form)
	}

	res, err := autor.PostForm(ts+"/posts/"+itoa(id)+"/edit", url.Values{
		"title": {"título nuevo"}, "content": {"contenido nuevo"}, "csrf": {token},
	})
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusSeeOther || res.Header.Get("Location") != "/posts/"+itoa(id) {
		t.Fatalf("editar debería volver al post, status=%d loc=%q", res.StatusCode, res.Header.Get("Location"))
	}
	var got models.Post
	if err := gdb.First(&got, id).Error; err != nil {
		t.Fatal(err)
	}
	if got.Title != "título nuevo" || got.Content != "contenido nuevo" || got.EditedAt == nil {
		t.Fatalf("el post no se editó bien: %+v", got)
	}
	detail := getBody(t, autor, ts+"/posts/"+itoa(id))
	if !strings.Contains(detail, "editado") || !strings.Contains(detail, "título nuevo") {
		t.Fatalf("el detalle debería mostrar la marca de editado; body: %.400s", detail)
	}

	otro, ts2, tokenOtro, _ := loginUser(t, s, gdb, "otro")
	res, err = otro.PostForm(ts2+"/posts/"+itoa(id)+"/edit", url.Values{
		"title": {"robado"}, "content": {"robado"}, "csrf": {tokenOtro},
	})
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusNotFound {
		t.Fatalf("editar un post ajeno debería dar 404, status=%d", res.StatusCode)
	}
	otroForm, err := otro.Get(ts2 + "/posts/" + itoa(id) + "/edit")
	if err != nil {
		t.Fatal(err)
	}
	otroForm.Body.Close()
	if otroForm.StatusCode != stdhttp.StatusNotFound {
		t.Fatalf("el formulario ajeno debería dar 404, status=%d", otroForm.StatusCode)
	}
}

// Un 422 de edición conserva el borrador y aplica las reglas del tipo.
func TestPostEditValidationKeepsDraft(t *testing.T) {
	s, gdb := newTestServer(t)
	autor, ts, token, autorID := loginUser(t, s, gdb, "autor2")
	id := seedPost(t, gdb, autorID, "short", "", "contenido original", 1, 0)

	res, err := autor.PostForm(ts+"/posts/"+itoa(id)+"/edit", url.Values{
		"content": {""}, "csrf": {token},
	})
	if err != nil {
		t.Fatal(err)
	}
	body := readBody(t, res)
	if res.StatusCode != stdhttp.StatusUnprocessableEntity || !strings.Contains(body, "no puede estar vacío") {
		t.Fatalf("contenido vacío debería dar 422 con el motivo; status=%d body: %.300s", res.StatusCode, body)
	}

	largo := strings.Repeat("x", 301)
	res, err = autor.PostForm(ts+"/posts/"+itoa(id)+"/edit", url.Values{
		"content": {largo}, "csrf": {token},
	})
	if err != nil {
		t.Fatal(err)
	}
	body = readBody(t, res)
	if res.StatusCode != stdhttp.StatusUnprocessableEntity || !strings.Contains(body, largo) {
		t.Fatalf("el 422 debería conservar el borrador; status=%d body: %.300s", res.StatusCode, body)
	}
}

// Borrar un post arrastra comentarios, votos, guardados, ocultos y avisos.
func TestPostDeleteCascade(t *testing.T) {
	s, gdb := newTestServer(t)
	autor, ts, token, autorID := loginUser(t, s, gdb, "autor3")
	com := models.Community{Slug: "juegos", Name: "Juegos", CreatedAt: models.Now()}
	if err := gdb.Create(&com).Error; err != nil {
		t.Fatal(err)
	}
	postID := seedPost(t, gdb, autorID, "short", "", "post a borrar", 1, 0)
	gdb.Model(&models.Post{}).Where("id = ?", postID).Update("community_id", com.ID)

	otro, ts2, tokenOtro, _ := loginUser(t, s, gdb, "otro3")
	commentOn(t, otro, ts2, tokenOtro, postID, 0, "comentario del otro")
	var cm models.Comment
	if err := gdb.Where("post_id = ?", postID).First(&cm).Error; err != nil {
		t.Fatal(err)
	}
	hxPost(t, otro, ts2, "/posts/"+itoa(postID)+"/vote?dir=up", tokenOtro, "vote-"+itoa(postID))
	hxPost(t, otro, ts2, "/comments/"+itoa(cm.ID)+"/vote?dir=up", tokenOtro, "cvote-"+itoa(cm.ID))
	for _, path := range []string{"/posts/" + itoa(postID) + "/save", "/posts/" + itoa(postID) + "/hide"} {
		res, err := otro.PostForm(ts2+path, url.Values{"csrf": {tokenOtro}})
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
	}
	if n := len(notificationsFor(t, gdb, autorID)); n == 0 {
		t.Fatal("debería haber avisos antes de borrar")
	}

	// Sin la palabra de confirmación no se borra.
	res, err := autor.PostForm(ts+"/posts/"+itoa(postID)+"/delete", url.Values{
		"confirmar": {"no"}, "csrf": {token},
	})
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusUnprocessableEntity {
		t.Fatalf("confirmación incorrecta debería dar 422, status=%d", res.StatusCode)
	}
	count := func(model any) int64 {
		t.Helper()
		var n int64
		if err := gdb.Model(model).Count(&n).Error; err != nil {
			t.Fatal(err)
		}
		return n
	}
	if count(&models.Post{}) != 1 {
		t.Fatal("el post no debería borrarse sin confirmar")
	}

	res, err = autor.PostForm(ts+"/posts/"+itoa(postID)+"/delete", url.Values{
		"confirmar": {"borrar"}, "csrf": {token},
	})
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusSeeOther || res.Header.Get("Location") != "/c/juegos" {
		t.Fatalf("borrar debería volver a la comunidad, status=%d loc=%q", res.StatusCode, res.Header.Get("Location"))
	}
	for _, tc := range []struct {
		name  string
		model any
	}{
		{"posts", &models.Post{}},
		{"comentarios", &models.Comment{}},
		{"votos", &models.Vote{}},
		{"votos de comentarios", &models.CommentVote{}},
		{"guardados", &models.SavedPost{}},
		{"ocultos", &models.HiddenPost{}},
		{"avisos", &models.Notification{}},
	} {
		if n := count(tc.model); n != 0 {
			t.Errorf("%s debería quedar vacío, hay %d", tc.name, n)
		}
	}
	res, err = autor.Get(ts + "/posts/" + itoa(postID))
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusNotFound {
		t.Fatalf("el post borrado debería dar 404, status=%d", res.StatusCode)
	}
}

// Editar y borrar piden sesión y conservan el destino.
func TestPostEditRequiresLogin(t *testing.T) {
	s, gdb := newTestServer(t)
	au := seedUser(t, gdb, "autor4")
	id := seedPost(t, gdb, au, "short", "", "post", 1, 0)
	c, ts := newClient(t, s)

	res, err := c.Get(ts + "/posts/" + itoa(id) + "/edit")
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusSeeOther || !strings.HasPrefix(res.Header.Get("Location"), "/login?next=") {
		t.Fatalf("editar sin sesión debería ir al login con next, status=%d loc=%q", res.StatusCode, res.Header.Get("Location"))
	}
}
