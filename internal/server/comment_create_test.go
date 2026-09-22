package server_test

import (
	"io"
	stdhttp "net/http"
	"net/url"
	"strings"
	"testing"

	"cdc/internal/models"
)

func TestCommentFlow(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	au := seedUser(t, gdb, "autor")
	id := seedPost(t, gdb, au, "short", "", "post con comentarios", 1, 0)
	gdb.Create(&models.User{Username: "comentarista", PasswordHash: mustHash(t, "clave12345"), CreatedAt: models.Now()})
	token := loginAs(t, c, ts, "comentarista", "clave12345")

	res, err := c.PostForm(ts+"/posts/"+itoa(id)+"/comments", url.Values{
		"content": {"primer comentario"}, "csrf": {token},
	})
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusSeeOther {
		t.Fatalf("comentar debería redirigir, status=%d", res.StatusCode)
	}

	res, _ = c.Get(ts + "/posts/" + itoa(id))
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if !strings.Contains(string(body), "primer comentario") {
		t.Fatal("el detalle debería mostrar el comentario")
	}
	if !strings.Contains(string(body), "comentarios (1)") {
		t.Fatal("el contador de comentarios debería ser 1")
	}
}

func TestCommentTooLong(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	au := seedUser(t, gdb, "autor")
	id := seedPost(t, gdb, au, "short", "", "post", 1, 0)
	parent := models.Comment{PostID: id, AuthorID: au, Content: "padre", CreatedAt: models.Now()}
	if err := gdb.Create(&parent).Error; err != nil {
		t.Fatal(err)
	}
	gdb.Create(&models.User{Username: "comentarista2", PasswordHash: mustHash(t, "clave12345"), CreatedAt: models.Now()})
	token := loginAs(t, c, ts, "comentarista2", "clave12345")

	vals := url.Values{
		"content":   {strings.Repeat("x", 1001)},
		"parent_id": {itoa(parent.ID)},
		"csrf":      {token},
	}
	res, err := c.PostForm(ts+"/posts/"+itoa(id)+"/comments", vals)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusUnprocessableEntity {
		t.Fatalf("comentario largo debería dar 422, status=%d", res.StatusCode)
	}
	html := string(body)
	if !strings.Contains(html, "supera los 1.000") {
		t.Errorf("el 422 debería explicar el motivo; body: %.300s", html)
	}
	if !strings.Contains(html, strings.Repeat("x", 1001)) {
		t.Error("el 422 debería conservar el borrador")
	}
	if !strings.Contains(html, `name="parent_id" value="`+itoa(parent.ID)+`"`) {
		t.Error("el 422 debería conservar el comentario padre")
	}
}

func TestCommentInvalidParentRerenders(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	au := seedUser(t, gdb, "autor")
	id := seedPost(t, gdb, au, "short", "", "post", 1, 0)
	gdb.Create(&models.User{Username: "comentarista4", PasswordHash: mustHash(t, "clave12345"), CreatedAt: models.Now()})
	token := loginAs(t, c, ts, "comentarista4", "clave12345")

	res, err := c.PostForm(ts+"/posts/"+itoa(id)+"/comments", url.Values{
		"content": {"respuesta huérfana"}, "parent_id": {"9999"}, "csrf": {token},
	})
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusUnprocessableEntity {
		t.Fatalf("un padre inexistente debería dar 422, status=%d", res.StatusCode)
	}
	html := string(body)
	if !strings.Contains(html, "comentario inexistente") || !strings.Contains(html, "respuesta huérfana") {
		t.Fatalf("el 422 debería volver al post con el error y el borrador; body: %.300s", html)
	}
}

func TestCommentRequiresLogin(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	au := seedUser(t, gdb, "autor")
	id := seedPost(t, gdb, au, "short", "", "post", 1, 0)
	res, err := c.PostForm(ts+"/posts/"+itoa(id)+"/comments", withCSRF(t, c, ts, url.Values{"content": {"x"}}))
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusUnauthorized {
		t.Fatalf("comentar sin login debería dar 401, status=%d", res.StatusCode)
	}
}

func TestCommentMissingPost(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	gdb.Create(&models.User{Username: "comentarista3", PasswordHash: mustHash(t, "clave12345"), CreatedAt: models.Now()})
	token := loginAs(t, c, ts, "comentarista3", "clave12345")

	res, err := c.PostForm(ts+"/posts/9999/comments", url.Values{"content": {"hola"}, "csrf": {token}})
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusNotFound {
		t.Fatalf("comentar un post inexistente debería dar 404, status=%d", res.StatusCode)
	}
}
