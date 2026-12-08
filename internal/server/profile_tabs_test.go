package server_test

import (
	"fmt"
	"io"
	stdhttp "net/http"
	"strings"
	"testing"

	"cdc/internal/models"
)

func TestProfilePrivateTabs(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	gdb.Create(&models.User{Username: "dueno", PasswordHash: mustHash(t, "clave12345"), CreatedAt: models.Now()})
	var u models.User
	gdb.Where("username = ?", "dueno").First(&u)
	seedPost(t, gdb, u.ID, "short", "", "algo del dueño", 1, 0)

	for _, tab := range []string{"upvoted", "downvoted", "hidden", "saved"} {
		t.Run("visitante/"+tab, func(t *testing.T) {
			res, _ := c.Get(ts + "/u/dueno?tab=" + tab)
			res.Body.Close()
			if res.StatusCode != stdhttp.StatusNotFound {
				t.Errorf("visitante en %s debería dar 404, status=%d", tab, res.StatusCode)
			}
		})
	}

	res, _ := c.Get(ts + "/u/dueno")
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	for _, tab := range []string{"upvoted", "downvoted", "hidden", "saved"} {
		if strings.Contains(string(body), "tab="+tab) {
			t.Errorf("el visitante no debería ver la pestaña %s", tab)
		}
	}
	if !strings.Contains(string(body), "tab=submitted") {
		t.Fatal("el visitante debería ver las pestañas públicas")
	}

	c2, ts2 := newClient(t, s)
	loginAs(t, c2, ts2, "dueno", "clave12345")
	for _, tab := range []string{"overview", "comments", "submitted", "upvoted", "downvoted", "hidden", "saved"} {
		t.Run("dueño/"+tab, func(t *testing.T) {
			res, _ := c2.Get(ts2 + "/u/dueno?tab=" + tab)
			res.Body.Close()
			if res.StatusCode != stdhttp.StatusOK {
				t.Errorf("el dueño en %s debería ver 200, status=%d", tab, res.StatusCode)
			}
		})
	}
}

func TestProfileVotedTabs(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	au := seedUser(t, gdb, "autor")
	good := seedPost(t, gdb, au, "short", "", "post bueno", 2, 0)
	bad := seedPost(t, gdb, au, "short", "", "post malo", 1, 0)
	gdb.Create(&models.User{Username: "voter", PasswordHash: mustHash(t, "clave12345"), CreatedAt: models.Now()})
	token := loginAs(t, c, ts, "voter", "clave12345")

	hxPost(t, c, ts, "/posts/"+itoa(good)+"/vote?dir=up", token, "")
	hxPost(t, c, ts, "/posts/"+itoa(bad)+"/vote?dir=down", token, "")

	res, _ := c.Get(ts + "/u/voter?tab=upvoted")
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if !strings.Contains(string(body), "post bueno") || strings.Contains(string(body), "post malo") {
		t.Fatalf("upvoted debería listar solo el post votado +; body: %.300s", body)
	}

	res, _ = c.Get(ts + "/u/voter?tab=downvoted")
	body, _ = io.ReadAll(res.Body)
	res.Body.Close()
	if !strings.Contains(string(body), "post malo") || strings.Contains(string(body), "post bueno") {
		t.Fatalf("downvoted debería listar solo el post votado −; body: %.300s", body)
	}
}

func TestProfileOverviewSectionsAndComments(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	au := seedUser(t, gdb, "autor")
	id := seedPost(t, gdb, au, "short", "", "post del perfil", 2, 0)
	cm := models.Comment{PostID: id, AuthorID: au, Content: "comentario del perfil", CreatedAt: models.Now()}
	if err := gdb.Create(&cm).Error; err != nil {
		t.Fatal(err)
	}

	res, _ := c.Get(ts + "/u/autor")
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	html := string(body)
	for _, want := range []string{"post del perfil", "comentario del perfil", ">posts<", ">comentarios<"} {
		if !strings.Contains(html, want) {
			t.Errorf("overview debería contener %q", want)
		}
	}
	if !strings.Contains(html, "/posts/"+itoa(id)+"?comentario="+itoa(cm.ID)+"#c"+itoa(cm.ID)) {
		t.Error("el comentario debería enlazar al contexto")
	}
}

func TestProfileSubmittedPagination(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	au := seedUser(t, gdb, "autor")
	for i := 0; i < 22; i++ {
		seedPost(t, gdb, au, "short", "", fmt.Sprintf("post %02d", i), 22-i, 0)
	}

	res, _ := c.Get(ts + "/u/autor?tab=submitted")
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if !strings.Contains(string(body), "pagina=2") {
		t.Fatalf("submitted debería paginar; body: %.300s", body)
	}

	res, _ = c.Get(ts + "/u/autor?tab=submitted&pagina=99")
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusNotFound {
		t.Fatalf("página fuera de rango debería dar 404, status=%d", res.StatusCode)
	}
}

func TestProfileOverviewOutOfRange(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	seedUser(t, gdb, "solo")

	res, _ := c.Get(ts + "/u/solo?tab=overview&pagina=2")
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusNotFound {
		t.Fatalf("overview fuera de rango debería dar 404, status=%d", res.StatusCode)
	}
}

func TestProfileCommentQuotelinkAbsolute(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	au := seedUser(t, gdb, "autor")
	postID := seedPost(t, gdb, au, "short", "", "post con citas", 1, 0)
	gdb.Create(&models.User{Username: "citador", PasswordHash: mustHash(t, "clave12345"), CreatedAt: models.Now()})
	token := loginAs(t, c, ts, "citador", "clave12345")
	cm := commentOn(t, c, ts, token, postID, 0, "comentario citado")
	commentOn(t, c, ts, token, postID, 0, "che >>"+itoa(cm)+" mirá")

	res, _ := c.Get(ts + "/u/citador?tab=comments")
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	want := `href="/posts/` + itoa(postID) + `?comentario=` + itoa(cm) + `#c` + itoa(cm) + `"`
	if !strings.Contains(string(body), want) {
		t.Fatalf("el quotelink del perfil debería apuntar al post (%s); body: %.400s", want, body)
	}
}
