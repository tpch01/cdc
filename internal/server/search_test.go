package server

import (
	"io"
	stdhttp "net/http"
	"net/http/httptest"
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
