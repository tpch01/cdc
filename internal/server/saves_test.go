package server_test

import (
	"io"
	stdhttp "net/http"
	"net/url"
	"strings"
	"testing"

	"cdc/internal/models"
)

func hxPost(t *testing.T, c *stdhttp.Client, ts, path, token, target string) (int, string) {
	t.Helper()
	req, _ := stdhttp.NewRequest("POST", ts+path, strings.NewReader(url.Values{"csrf": {token}}.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("HX-Request", "true")
	if target != "" {
		req.Header.Set("HX-Target", target)
	}
	res, err := c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	return res.StatusCode, string(body)
}

func TestSaveToggle(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	au := seedUser(t, gdb, "autor")
	id := seedPost(t, gdb, au, "short", "", "post guardable", 1, 0)
	gdb.Create(&models.User{Username: "guardador", PasswordHash: mustHash(t, "clave12345"), CreatedAt: models.Now()})
	token := loginAs(t, c, ts, "guardador", "clave12345")

	st, body := hxPost(t, c, ts, "/posts/"+itoa(id)+"/save", token, "save-"+itoa(id))
	if st != stdhttp.StatusOK || !strings.Contains(body, "guardado") {
		t.Fatalf("guardar: status=%d body=%.200s", st, body)
	}
	var n int64
	gdb.Model(&models.SavedPost{}).Where("post_id = ?", id).Count(&n)
	if n != 1 {
		t.Fatalf("saved_posts debería tener 1 fila, tiene %d", n)
	}

	res, err := c.Get(ts + "/u/guardador?tab=saved")
	if err != nil {
		t.Fatal(err)
	}
	page, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if !strings.Contains(string(page), "post guardable") || !strings.Contains(string(page), "quitar") {
		t.Fatalf("saved debería listar el post con quitar; body: %.300s", page)
	}

	st, body = hxPost(t, c, ts, "/posts/"+itoa(id)+"/save", token, "save-"+itoa(id))
	if st != stdhttp.StatusOK || !strings.Contains(body, "guardar") {
		t.Fatalf("desguardar: status=%d body=%.200s", st, body)
	}
	gdb.Model(&models.SavedPost{}).Where("post_id = ?", id).Count(&n)
	if n != 0 {
		t.Fatalf("saved_posts debería quedar vacío, tiene %d", n)
	}
}

func TestSaveMissingPost(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	gdb.Create(&models.User{Username: "tester", PasswordHash: mustHash(t, "clave12345"), CreatedAt: models.Now()})
	token := loginAs(t, c, ts, "tester", "clave12345")
	st, _ := hxPost(t, c, ts, "/posts/9999/save", token, "save-9999")
	if st != stdhttp.StatusNotFound {
		t.Fatalf("guardar un post inexistente debería dar 404, status=%d", st)
	}
}

func TestHideRemovesFromFeedAndSearch(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	au := seedUser(t, gdb, "autor")
	id := seedPost(t, gdb, au, "short", "", "post ocultable unico", 1, 0)
	gdb.Create(&models.User{Username: "ocultador", PasswordHash: mustHash(t, "clave12345"), CreatedAt: models.Now()})
	token := loginAs(t, c, ts, "ocultador", "clave12345")

	st, body := hxPost(t, c, ts, "/posts/"+itoa(id)+"/hide", token, "post-"+itoa(id))
	if st != stdhttp.StatusOK || strings.TrimSpace(body) != "" {
		t.Fatalf("ocultar debería responder vacío: status=%d body=%q", st, body)
	}

	res, _ := c.Get(ts + "/")
	home, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if strings.Contains(string(home), "post ocultable unico") {
		t.Fatal("el feed no debería mostrar posts ocultos")
	}
	res, _ = c.Get(ts + "/buscar?q=ocultable")
	search, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if strings.Contains(string(search), "post ocultable unico") {
		t.Fatal("la búsqueda no debería mostrar posts ocultos")
	}

	res, _ = c.Get(ts + "/u/ocultador?tab=hidden")
	hidden, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if !strings.Contains(string(hidden), "post ocultable unico") || !strings.Contains(string(hidden), "mostrar") {
		t.Fatalf("hidden debería listar el post con mostrar; body: %.300s", hidden)
	}

	// El detalle resuelve el estado oculto para el botón mostrar/ocultar.
	res, _ = c.Get(ts + "/posts/" + itoa(id))
	detail, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if !strings.Contains(string(detail), "mostrar post") {
		t.Fatalf("el detalle debería ofrecer mostrar; body: %.300s", detail)
	}

	hxPost(t, c, ts, "/posts/"+itoa(id)+"/hide", token, "post-"+itoa(id))
	res, _ = c.Get(ts + "/")
	home, _ = io.ReadAll(res.Body)
	res.Body.Close()
	if !strings.Contains(string(home), "post ocultable unico") {
		t.Fatal("tras mostrar, el post debería volver al feed")
	}
}

func TestHideThreadRowRemovesRow(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	au := seedUser(t, gdb, "autor")
	id := seedPost(t, gdb, au, "short", "", "hilo ocultable unico", 1, 0)
	gdb.Create(&models.User{Username: "ocultador", PasswordHash: mustHash(t, "clave12345"), CreatedAt: models.Now()})
	token := loginAs(t, c, ts, "ocultador", "clave12345")

	// En un board el target del swap es la fila del hilo (thread-N): el
	// server debe responder vacío para que htmx la elimine completa.
	st, body := hxPost(t, c, ts, "/posts/"+itoa(id)+"/hide", token, "thread-"+itoa(id))
	if st != stdhttp.StatusOK || strings.TrimSpace(body) != "" {
		t.Fatalf("ocultar desde board debería responder vacío: status=%d body=%q", st, body)
	}
	var n int64
	gdb.Model(&models.HiddenPost{}).Where("post_id = ?", id).Count(&n)
	if n != 1 {
		t.Fatalf("hidden_posts debería tener 1 fila, tiene %d", n)
	}
}
