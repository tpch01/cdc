package server

import (
	"net/http"
)

const (
	temaCookie   = "cdc_tema"
	themeCookie  = "cdc_theme"
	temaDefault  = "azul"
	themeAuto    = "auto"
	themeLight   = "claro"
	themeDark    = "oscuro"
	themeMaxAge  = 365 * 24 * 3600
	themeDefault = themeAuto
)

// temas es la lista de paletas disponibles; "azul" es el default de @theme.
var temas = []string{
	"azul", "yotsuba", "verde", "morado",
	"burichan", "rojo", "rosa", "gris", "cafe", "naranja",
}

// validTheme devuelve true si el valor es un modo (claro/oscuro) soportado.
func validTheme(v string) bool {
	return v == themeAuto || v == themeLight || v == themeDark
}

// validTema devuelve true si el valor es una paleta soportada.
func validTema(v string) bool {
	for _, t := range temas {
		if v == t {
			return true
		}
	}
	return false
}

// themeOf lee la preferencia de modo desde la cookie, con fallback a auto.
func themeOf(r *http.Request) string {
	c, err := r.Cookie(themeCookie)
	if err != nil || !validTheme(c.Value) {
		return themeDefault
	}
	return c.Value
}

// temaOf lee la preferencia de paleta desde la cookie, con fallback a azul.
func temaOf(r *http.Request) string {
	c, err := r.Cookie(temaCookie)
	if err != nil || !validTema(c.Value) {
		return temaDefault
	}
	return c.Value
}

func (s *Server) setThemeCookie(w http.ResponseWriter, r *http.Request, theme string) {
	http.SetCookie(w, &http.Cookie{
		Name:     themeCookie,
		Value:    theme,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   isHTTPS(r),
		MaxAge:   themeMaxAge,
	})
}

func (s *Server) setTemaCookie(w http.ResponseWriter, r *http.Request, tema string) {
	http.SetCookie(w, &http.Cookie{
		Name:     temaCookie,
		Value:    tema,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   isHTTPS(r),
		MaxAge:   themeMaxAge,
	})
}

func (s *Server) handleSettingsForm(w http.ResponseWriter, r *http.Request) {
	p := s.page(r, "ajustes")
	p.Theme = themeOf(r)
	p.Tema = temaOf(r)
	p.Temas = temas
	s.render(w, r, "settings", p, http.StatusOK)
}

func (s *Server) handleSettingsSave(w http.ResponseWriter, r *http.Request) {
	theme := r.FormValue("theme")
	if !validTheme(theme) {
		theme = themeDefault
	}
	s.setThemeCookie(w, r, theme)
	tema := r.FormValue("tema")
	if !validTema(tema) {
		tema = temaDefault
	}
	s.setTemaCookie(w, r, tema)
	http.Redirect(w, r, "/settings", http.StatusSeeOther)
}
