package server

import "testing"

// TestPaletteGroupsCoverCatalog cuida que ninguna paleta quede fuera de una
// familia y que no haya grupos vacíos en /settings.
func TestPaletteGroupsCoverCatalog(t *testing.T) {
	seen := map[string]bool{}
	for _, g := range paletteGroups() {
		if len(g.Palettes) == 0 {
			t.Errorf("la familia %q no debería estar vacía", g.Label)
		}
		for _, p := range g.Palettes {
			if seen[p.ID] {
				t.Errorf("la paleta %q aparece en más de una familia", p.ID)
			}
			seen[p.ID] = true
		}
	}
	for _, p := range paletas {
		if !seen[p.ID] {
			t.Errorf("la paleta %q no pertenece a ninguna familia", p.ID)
		}
	}
}
