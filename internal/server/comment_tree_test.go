package server_test

import (
	"io"
	stdhttp "net/http"
	"net/url"
	"strings"
	"testing"

	"cdc/internal/models"
)

func commentOn(t *testing.T, c *stdhttp.Client, ts, token string, postID uint, parentID uint, content string) uint {
	t.Helper()
	vals := url.Values{"content": {content}, "csrf": {token}}
	if parentID != 0 {
		vals.Set("parent_id", itoa(parentID))
	}
	res, err := c.PostForm(ts+"/posts/"+itoa(postID)+"/comments", vals)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusSeeOther {
		t.Fatalf("comentar: status=%d", res.StatusCode)
	}
	loc := res.Header.Get("Location")
	i := strings.LastIndex(loc, "#c")
	if i < 0 {
		t.Fatalf("el redirect debería apuntar al comentario: %q", loc)
	}
	var id uint
	for _, ch := range loc[i+2:] {
		if ch < '0' || ch > '9' {
			break
		}
		id = id*10 + uint(ch-'0')
	}
	return id
}

func TestCommentNestedAndQuotelink(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	au := seedUser(t, gdb, "autor")
	id := seedPost(t, gdb, au, "short", "", "post con hilo", 1, 0)
	gdb.Create(&models.User{Username: "comentarista", PasswordHash: mustHash(t, "clave12345"), CreatedAt: models.Now()})
	token := loginAs(t, c, ts, "comentarista", "clave12345")

	root := commentOn(t, c, ts, token, id, 0, "comentario raíz")
	child := commentOn(t, c, ts, token, id, root, ">>"+itoa(root)+" respuesta anidada")

	res, _ := c.Get(ts + "/posts/" + itoa(id))
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	html := string(body)
	if !strings.Contains(html, "comentario raíz") || !strings.Contains(html, "respuesta anidada") {
		t.Fatal("el hilo debería mostrar ambos comentarios")
	}
	if !strings.Contains(html, `id="c`+itoa(root)+`"`) || !strings.Contains(html, `id="c`+itoa(child)+`"`) {
		t.Fatal("los comentarios deberían tener su ancla")
	}
	if !strings.Contains(html, `href="#c`+itoa(root)+`"`) {
		t.Fatal(">>root debería quedar como quotelink")
	}
	if !strings.Contains(html, `class="comment"`) {
		t.Fatal("los comentarios deberían usar el bloque comment")
	}
}

func TestCommentParentFromOtherPostRejected(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	au := seedUser(t, gdb, "autor")
	postA := seedPost(t, gdb, au, "short", "", "post A", 1, 0)
	postB := seedPost(t, gdb, au, "short", "", "post B", 1, 0)
	gdb.Create(&models.User{Username: "comentarista2", PasswordHash: mustHash(t, "clave12345"), CreatedAt: models.Now()})
	token := loginAs(t, c, ts, "comentarista2", "clave12345")

	rootA := commentOn(t, c, ts, token, postA, 0, "raíz de A")

	res, err := c.PostForm(ts+"/posts/"+itoa(postB)+"/comments", url.Values{
		"content": {"respuesta cruzada"}, "csrf": {token}, "parent_id": {itoa(rootA)},
	})
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusUnprocessableEntity {
		t.Fatalf("responder a un comentario de otro post debería dar 422, status=%d", res.StatusCode)
	}
}

func TestCommentUpdatesBump(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	au := seedUser(t, gdb, "autor")
	id := seedPost(t, gdb, au, "short", "", "post para bump", 48, 0)
	gdb.Create(&models.User{Username: "bumper", PasswordHash: mustHash(t, "clave12345"), CreatedAt: models.Now()})
	token := loginAs(t, c, ts, "bumper", "clave12345")

	commentOn(t, c, ts, token, id, 0, "bumpeo")

	var post models.Post
	if err := gdb.First(&post, id).Error; err != nil {
		t.Fatal(err)
	}
	if post.LastCommentAt <= models.Now()-3600 {
		t.Fatal("last_comment_at debería actualizarse al comentar")
	}
}
