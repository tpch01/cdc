package server

import (
	"io"
	stdhttp "net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"cdc/internal/dbtest"
	"cdc/internal/models"
)

func TestLikeEscape(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"hola", "hola"},
		{"100%", `100\%`},
		{"a_b", `a\_b`},
		{`back\slash`, `back\\slash`},
		{`%_\`, `\%\_\\`},
	}
	for _, tc := range cases {
		t.Run(tc.in, func(t *testing.T) {
			if got := likeEscape(tc.in); got != tc.want {
				t.Errorf("likeEscape(%q)=%q, esperaba %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestSearchMatchesTitle(t *testing.T) {
	gdb := dbtest.OpenTest(t)
	s := NewServer(gdb, []byte("test-secret"), Options{})
	ts := httptest.NewServer(s)
	defer ts.Close()

	au := models.User{Username: "autors", PasswordHash: "x", CreatedAt: models.Now()}
	if err := gdb.Create(&au).Error; err != nil {
		t.Fatal(err)
	}
	now := models.Now()
	gdb.Create(&models.Post{AuthorID: au.ID, Kind: "long", Title: "guía de juegos retro", Content: "contenido x", CreatedAt: now})
	gdb.Create(&models.Post{AuthorID: au.ID, Kind: "short", Title: "", Content: "otra cosa", CreatedAt: now})

	res, err := stdhttp.Get(ts.URL + "/buscar?q=juegos")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusOK {
		t.Fatalf("buscar: status=%d", res.StatusCode)
	}
	html := string(body)
	if !strings.Contains(html, "guía de juegos retro") {
		t.Fatal("la búsqueda debería matchear por título")
	}
	if strings.Contains(html, "otra cosa") {
		t.Fatal("no debería matchear posts irrelevantes")
	}
}

func TestSearchURLKeepsQuery(t *testing.T) {
	cases := []struct{ in, want string }{
		{"hola", "/buscar?q=hola"},
		{"hola mundo", "/buscar?q=hola+mundo"},
		{"a&b", "/buscar?q=a%26b"},
	}
	for _, tc := range cases {
		if got := searchURL(tc.in); got != tc.want {
			t.Errorf("searchURL(%q)=%q, esperaba %q", tc.in, got, tc.want)
		}
	}
}

func TestSearchPagination(t *testing.T) {
	gdb := dbtest.OpenTest(t)
	s := NewServer(gdb, []byte("test-secret"), Options{})
	ts := httptest.NewServer(s)
	defer ts.Close()

	au := models.User{Username: "autors", PasswordHash: "x", CreatedAt: models.Now()}
	if err := gdb.Create(&au).Error; err != nil {
		t.Fatal(err)
	}
	now := models.Now()
	// 21 posts que matchean "paginable": dos páginas.
	for i := 0; i < 21; i++ {
		gdb.Create(&models.Post{
			AuthorID: au.ID, Kind: models.KindShort,
			Content: "paginable " + strconv.Itoa(i), CreatedAt: now - int64(i),
		})
	}

	res, err := stdhttp.Get(ts.URL + "/buscar?q=paginable")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusOK {
		t.Fatalf("buscar: status=%d", res.StatusCode)
	}
	if !strings.Contains(string(body), "q=paginable&amp;pagina=2") {
		t.Fatalf("el pager debería conservar q; body: %.400s", body)
	}
	if strings.Contains(string(body), "paginable 20") {
		t.Fatal("la página 1 no debería traer el post 21")
	}

	res, err = stdhttp.Get(ts.URL + "/buscar?q=paginable&pagina=2")
	if err != nil {
		t.Fatal(err)
	}
	body, _ = io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusOK || !strings.Contains(string(body), "paginable 20") {
		t.Fatalf("la página 2 debería traer el post más viejo: status=%d body=%.400s", res.StatusCode, body)
	}

	res, err = stdhttp.Get(ts.URL + "/buscar?q=paginable&pagina=99")
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusNotFound {
		t.Fatalf("página fuera de rango debería dar 404, status=%d", res.StatusCode)
	}
}
