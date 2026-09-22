package server

import (
	"net/http"
	"slices"
	"strconv"
)

const (
	paletteCookie = "cdc_tema"
	modeCookie    = "cdc_theme"
	densityCookie = "cdc_densidad"
	widthCookie   = "cdc_ancho"
	fontCookie    = "cdc_fuente"
	linksCookie   = "cdc_links"
	imagesCookie  = "cdc_imagenes"
	railsCookie   = "cdc_rails"
	historyCookie = "cdc_historial"
	tabCookie     = "cdc_tab"
	quoteCookie   = "cdc_cita"
	perPageCookie = "cdc_por_pagina"

	paletteDefault = "azul"
	modeAuto       = "auto"
	modeLight      = "claro"
	modeDark       = "oscuro"
	prefMaxAge     = 365 * 24 * 3600
	modeDefault    = modeAuto
	tabDefault     = "recientes"
)

// Valores de las preferencias de presentación. van en español, como la copia
// y las URLs.
const (
	densidadComoda   = "comoda"
	densidadCompacta = "compacta"
	anchoFijo        = "fijo"
	anchoFluido      = "fluido"
	fuenteChica      = "12"
	fuenteBase       = "13"
	fuenteGrande     = "15"
	prefSi           = "si"
	prefNo           = "no"
)

// paletas es la lista de paletas disponibles; "azul" es el default de @theme.
var paletas = []string{
	"azul", "yotsuba", "verde", "morado",
	"burichan", "rojo", "rosa", "gris", "cafe", "naranja",
}

// perPageOptions son los tamaños de página ofrecidos en /settings; el default
// sigue siendo feedLimit.
var perPageOptions = []int{feedLimit, 30, 50}

// validMode devuelve true si el valor es un modo (claro/oscuro) soportado.
func validMode(v string) bool {
	return v == modeAuto || v == modeLight || v == modeDark
}

// validPalette devuelve true si el valor es una paleta soportada.
func validPalette(v string) bool {
	return slices.Contains(paletas, v)
}

// choiceOf lee una preferencia de cookie: si falta o no está en la allowlist
// cae al default.
func choiceOf(r *http.Request, name, def string, valid ...string) string {
	c, err := r.Cookie(name)
	if err != nil || !slices.Contains(valid, c.Value) {
		return def
	}
	return c.Value
}

// flagOf lee una preferencia booleana guardada como si/no.
func flagOf(r *http.Request, name string, def bool) bool {
	c, err := r.Cookie(name)
	if err != nil || (c.Value != prefSi && c.Value != prefNo) {
		return def
	}
	return c.Value == prefSi
}

// modeOf lee la preferencia de modo desde la cookie, con fallback a auto.
func modeOf(r *http.Request) string {
	return choiceOf(r, modeCookie, modeDefault, modeAuto, modeLight, modeDark)
}

// paletteOf lee la preferencia de paleta desde la cookie, con fallback a azul.
func paletteOf(r *http.Request) string {
	return choiceOf(r, paletteCookie, paletteDefault, paletas...)
}

// perPageOf lee el tamaño de página pedido, con fallback a feedLimit.
func perPageOf(r *http.Request) int {
	v := choiceOf(r, perPageCookie, strconv.Itoa(feedLimit), perPageValues()...)
	n, err := strconv.Atoi(v)
	if err != nil {
		return feedLimit
	}
	return n
}

// limitOf es el tamaño de página efectivo del request.
func limitOf(r *http.Request) int { return perPageOf(r) }

func perPageValues() []string {
	out := make([]string, len(perPageOptions))
	for i, n := range perPageOptions {
		out[i] = strconv.Itoa(n)
	}
	return out
}

// prefsOf arma las preferencias de presentación del request.
func prefsOf(r *http.Request) Prefs {
	return Prefs{
		Densidad:  choiceOf(r, densityCookie, densidadComoda, densidadComoda, densidadCompacta),
		Ancho:     choiceOf(r, widthCookie, anchoFijo, anchoFijo, anchoFluido),
		Fuente:    choiceOf(r, fontCookie, fuenteBase, fuenteChica, fuenteBase, fuenteGrande),
		Links:     flagOf(r, linksCookie, true),
		Imagenes:  flagOf(r, imagesCookie, true),
		Rails:     flagOf(r, railsCookie, true),
		Historial: flagOf(r, historyCookie, true),
		Tab:       choiceOf(r, tabCookie, tabDefault, feedTabs...),
		Cita:      flagOf(r, quoteCookie, true),
		PerPage:   perPageOf(r),
	}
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
	s.render(w, r, "settings", SettingsData{
		Page:           p,
		Palettes:       paletas,
		PerPageOptions: perPageOptions,
		FeedTabs:       feedTabs,
	}, http.StatusOK)
}

func (s *Server) handleSettingsSave(w http.ResponseWriter, r *http.Request) {
	set := func(name, value string) { s.setPrefCookie(w, r, name, value) }
	set(modeCookie, formChoice(r, "theme", modeDefault, modeAuto, modeLight, modeDark))
	set(paletteCookie, formChoice(r, "tema", paletteDefault, paletas...))
	set(densityCookie, formChoice(r, "densidad", densidadComoda, densidadComoda, densidadCompacta))
	set(widthCookie, formChoice(r, "ancho", anchoFijo, anchoFijo, anchoFluido))
	set(fontCookie, formChoice(r, "fuente", fuenteBase, fuenteChica, fuenteBase, fuenteGrande))
	set(linksCookie, formChoice(r, "links", prefSi, prefSi, prefNo))
	set(imagesCookie, formChoice(r, "imagenes", prefSi, prefSi, prefNo))
	set(railsCookie, formChoice(r, "rails", prefSi, prefSi, prefNo))
	set(historyCookie, formChoice(r, "historial", prefSi, prefSi, prefNo))
	set(quoteCookie, formChoice(r, "cita", prefSi, prefSi, prefNo))
	set(tabCookie, formChoice(r, "tab", tabDefault, feedTabs...))
	set(perPageCookie, formChoice(r, "por_pagina", strconv.Itoa(feedLimit), perPageValues()...))
	http.Redirect(w, r, "/settings", http.StatusSeeOther)
}

// handleSettingsHistoryClear borra la cookie de últimos visitados.
func (s *Server) handleSettingsHistoryClear(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:     recentCookie,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   isHTTPS(r),
		MaxAge:   -1,
	})
	http.Redirect(w, r, "/settings", http.StatusSeeOther)
}

// formChoice valida el campo del formulario contra la allowlist: un valor
// manipulado cae al default en vez de guardarse.
func formChoice(r *http.Request, field, def string, valid ...string) string {
	v := r.FormValue(field)
	if !slices.Contains(valid, v) {
		return def
	}
	return v
}
