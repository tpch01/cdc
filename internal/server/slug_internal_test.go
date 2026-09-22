package server

import (
	"strings"
	"testing"

	"cdc/internal/dbtest"
	"cdc/internal/models"
)

func TestSlugify(t *testing.T) {
	cases := []struct{ in, want string }{
		{"Tecnología Retro", "tecnologia-retro"},
		{"  Ñandú & Cía.  ", "nandu-cia"},
		{"a--b", "a-b"},
		{"---", ""},
		{"¡Hola!", "hola"},
		{"Juegos 2", "juegos-2"},
		{strings.Repeat("a", 50), strings.Repeat("a", 40)},
	}
	for _, tc := range cases {
		if got := slugify(tc.in); got != tc.want {
			t.Errorf("slugify(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestUniqueSlug(t *testing.T) {
	gdb := dbtest.OpenTest(t)
	create := func(slug string) {
		t.Helper()
		c := models.Community{Slug: slug, Name: slug, CreatedAt: models.Now()}
		if err := gdb.Create(&c).Error; err != nil {
			t.Fatal(err)
		}
	}
	create("juegos")

	got, err := uniqueSlug(gdb, "juegos")
	if err != nil {
		t.Fatal(err)
	}
	if got != "juegos-2" {
		t.Fatalf("uniqueSlug = %q, want juegos-2", got)
	}
	create("juegos-2")
	if got, err = uniqueSlug(gdb, "juegos"); err != nil || got != "juegos-3" {
		t.Fatalf("uniqueSlug = %q (%v), want juegos-3", got, err)
	}

	// Un slug base de 40 bytes con sufijo se recorta para no superar el máximo.
	long := strings.Repeat("a", maxCommunitySlug)
	create(long)
	got, err = uniqueSlug(gdb, long)
	if err != nil {
		t.Fatal(err)
	}
	if got != strings.Repeat("a", maxCommunitySlug-2)+"-2" || len(got) != maxCommunitySlug {
		t.Fatalf("uniqueSlug recortado = %q (len %d)", got, len(got))
	}
}
