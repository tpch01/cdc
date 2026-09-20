package server

import (
	"io/fs"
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
