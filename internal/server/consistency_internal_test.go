package server

import (
	"io/fs"
	"regexp"
	"slices"
	"strings"
	"testing"

	"cdc/web"
)

// Si se agrega un template de página o un asset y se olvida registrarlo, estos
// tests lo detectan antes que el runtime.
func TestTemplatePagesRegistered(t *testing.T) {
	for _, p := range pages {
		if _, err := fs.Stat(web.Templates, "templates/"+p+".html"); err != nil {
			t.Errorf("la página %q está en pages pero no en el FS: %v", p, err)
		}
	}

	entries, err := fs.ReadDir(web.Templates, "templates")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || name == "base.html" || !strings.HasSuffix(name, ".html") {
			continue
		}
		page := strings.TrimSuffix(name, ".html")
		if !slices.Contains(pages, page) {
			t.Errorf("el template %q existe pero no está en pages (render.go)", name)
		}
	}
}

func TestStaticAssetsRegistered(t *testing.T) {
	sub, err := fs.Sub(web.Static, "static")
	if err != nil {
		t.Fatal(err)
	}
	for name := range staticMIME {
		if _, err := fs.Stat(sub, name); err != nil {
			t.Errorf("%q está en staticMIME pero no en el FS: %v", name, err)
		}
	}
	err = fs.WalkDir(sub, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		if _, ok := staticMIME[path]; !ok {
			t.Errorf("el asset %q no tiene content-type en staticMIME", path)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// vocabularioUI son los sinónimos que la UI ya no dice (docs/design.md). El
// test mira el texto visible de cada template —sin tags, atributos ni
// acciones— para que no vuelvan: así "tema" puede seguir en la cookie
// cdc_tema, el atributo data-tema o las clases .tema-*, que quedan dentro de
// los tags.
var vocabularioUI = []*regexp.Regexp{
	regexp.MustCompile(`(?i)\bkarma\b`),
	regexp.MustCompile(`(?i)\bfavoritos?\b`),
	regexp.MustCompile(`(?i)\bcategorías?\b`),
	regexp.MustCompile(`(?i)\bboards?\b`),
	regexp.MustCompile(`(?i)\bhilos?\b`),
	regexp.MustCompile(`(?i)\brespuestas?\b`),
	regexp.MustCompile(`(?i)\bpts\b`),
	regexp.MustCompile(`(?i)\btemas?\b`),
	regexp.MustCompile(`\bR:`),
}

var (
	htmlTag     = regexp.MustCompile(`<[^>]*>`)
	tplAction   = regexp.MustCompile(`(?s)\{\{.*?\}\}`)
	emptySpaces = regexp.MustCompile(`\s+`)
)

func TestUIVocabulary(t *testing.T) {
	err := fs.WalkDir(web.Templates, "templates", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".html") {
			return err
		}
		b, err := fs.ReadFile(web.Templates, path)
		if err != nil {
			return err
		}
		text := tplAction.ReplaceAllString(string(b), " ")
		text = htmlTag.ReplaceAllString(text, " ")
		text = emptySpaces.ReplaceAllString(text, " ")
		for _, re := range vocabularioUI {
			if bad := re.FindString(text); bad != "" {
				t.Errorf("%s dice %q en el texto visible; el vocabulario está en docs/design.md", path, bad)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
