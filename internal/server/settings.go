package server

import (
	"net/http"
	"slices"
)

const (
	paletteCookie  = "cdc_tema"
	modeCookie     = "cdc_theme"
	paletteDefault = "azul"
	modeAuto       = "auto"
	modeLight      = "claro"
	modeDark       = "oscuro"
	prefMaxAge     = 365 * 24 * 3600
	modeDefault    = modeAuto
)

// paletas es la lista de paletas disponibles; "azul" es el default de @theme.
var paletas = []string{
	"azul", "yotsuba", "verde", "morado",
	"burichan", "rojo", "rosa", "gris", "cafe", "naranja",
}

// validMode devuelve true si el valor es un modo (claro/oscuro) soportado.
func validMode(v string) bool {
	return v == modeAuto || v == modeLight || v == modeDark
}

// validPalette devuelve true si el valor es una paleta soportada.
func validPalette(v string) bool {
	return slices.Contains(paletas, v)
}

// modeOf lee la preferencia de modo desde la cookie, con fallback a auto.
func modeOf(r *http.Request) string {
	c, err := r.Cookie(modeCookie)
	if err != nil || !validMode(c.Value) {
		return modeDefault
	}
	return c.Value
}

// paletteOf lee la preferencia de paleta desde la cookie, con fallback a azul.
func paletteOf(r *http.Request) string {
	c, err := r.Cookie(paletteCookie)
	if err != nil || !validPalette(c.Value) {
		return paletteDefault
	}
	return c.Value
}

func (s *Server) setPrefCookie(w http.ResponseWriter, r *http.Request, name, value string) {
	http.SetCookie(w, &http.Cookie{
		Name:     name,
		Value:    value,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   isHTTPS(r),
		MaxAge:   prefMaxAge,
	})
}

func (s *Server) handleSettingsForm(w http.ResponseWriter, r *http.Request) {
	p := s.page(r, "ajustes")
	p.Layout = layoutDocumento
	p.ThemeMode = modeOf(r)
	p.Palette = paletteOf(r)
	p.Palettes = paletas
	s.render(w, r, "settings", p, http.StatusOK)
}

func (s *Server) handleSettingsSave(w http.ResponseWriter, r *http.Request) {
	mode := r.FormValue("theme")
	if !validMode(mode) {
		mode = modeDefault
	}
	s.setPrefCookie(w, r, modeCookie, mode)
	palette := r.FormValue("tema")
	if !validPalette(palette) {
		palette = paletteDefault
	}
	s.setPrefCookie(w, r, paletteCookie, palette)
	http.Redirect(w, r, "/settings", http.StatusSeeOther)
}
