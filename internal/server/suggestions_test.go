package server_test

import (
	"io"
	stdhttp "net/http"
	"strings"
	"testing"

	"cdc/internal/models"
)

// getRaw hace el GET y devuelve el status y el body sin exigir 200.
func getRaw(t *testing.T, c *stdhttp.Client, url string) (int, string) {
	t.Helper()
	res, err := c.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	return res.StatusCode, string(body)
}

func TestSearchSuggestions(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	au := seedUser(t, gdb, "damasko")
	seedPost(t, gdb, au, "short", "", "una palabrita rara", 1, 0)

	// Query corta: cuerpo vacío, así el contenedor queda :empty y el dropdown
	// no se muestra.
	st, body := getRaw(t, c, ts+"/buscar/sugerencias?q=a")
	if st != stdhttp.StatusOK || body != "" {
		t.Fatalf("query corta: status=%d body=%q, se esperaba 200 vacío", st, body)
	}

	st, body = getRaw(t, c, ts+"/buscar/sugerencias?q=damasko")
	if st != stdhttp.StatusOK {
		t.Fatalf("sugerencias: status=%d", st)
	}
	if !strings.Contains(body, `href="/u/damasko"`) || !strings.Contains(body, "@damasko") {
		t.Fatalf("debería sugerir el usuario; body: %.300s", body)
	}

	st, body = getRaw(t, c, ts+"/buscar/sugerencias?q=palabrita")
	if st != stdhttp.StatusOK || !strings.Contains(body, `href="/posts/`) || !strings.Contains(body, "palabrita") {
		t.Fatalf("debería sugerir el post; status=%d body: %.300s", st, body)
	}
	if !strings.Contains(body, "ver todos los resultados") {
		t.Fatal("las sugerencias deberían enlazar a la búsqueda completa")
	}

	st, body = getRaw(t, c, ts+"/buscar/sugerencias?q=zzzzzz")
	if st != stdhttp.StatusOK || !strings.Contains(body, "sin resultados") {
		t.Fatalf("sin coincidencias debería avisar; status=%d body: %.200s", st, body)
	}
}

func TestSearchSuggestionsEscape(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	au := seedUser(t, gdb, "autor")
	seedPost(t, gdb, au, "short", "", "<script>alert(1)</script>", 1, 0)

	_, body := getRaw(t, c, ts+"/buscar/sugerencias?q=script")
	if strings.Contains(body, "<script>") {
		t.Fatal("el contenido del post no debería inyectarse en las sugerencias")
	}
}

func TestSearchSuggestionsHideHidden(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	au := seedUser(t, gdb, "autor")
	id := seedPost(t, gdb, au, "short", "", "post ocultito", 1, 0)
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

	if _, body := getRaw(t, c, ts+"/buscar/sugerencias?q=ocultito"); strings.Contains(body, "post ocultito") {
		t.Fatal("un post oculto no debería aparecer en las sugerencias de ese usuario")
	}
	anon, tsAnon := newClient(t, s)
	if _, body := getRaw(t, anon, tsAnon+"/buscar/sugerencias?q=ocultito"); !strings.Contains(body, "post ocultito") {
		t.Fatal("para un anónimo el post sigue visible")
	}
}

func TestHeaderHasSuggestionAttrs(t *testing.T) {
	s, _ := newTestServer(t)
	c, ts := newClient(t, s)
	html := getBody(t, c, ts+"/")
	for _, want := range []string{
		"search-form",
		`hx-get="/buscar/sugerencias"`,
		`hx-trigger="input changed delay:250ms"`,
		`hx-target="#sugerencias"`,
		`id="sugerencias"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("el header debería tener %q", want)
		}
	}
}
