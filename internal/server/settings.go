package server

import (
	"net/http"
	"slices"
	"strconv"

	"cdc/internal/models"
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

// Palette es un tema del tablón: el id viaja en la cookie cdc_tema y en la
// clase .tema-{id}; Label y Blurb son la copia de /settings y Family agrupa
// el catálogo en el formulario.
type Palette struct {
	ID     string
	Label  string
	Blurb  string
	Family string
}

// Familias del catálogo, en el orden en que se muestran en /settings.
const (
	paletteFamilyBase       = "base"
	paletteFamilyImageboard = "imageboard"
	paletteFamilySistemas   = "sistemas"
	paletteFamily2000       = "2000"
)

var paletteFamilies = []struct{ Key, Label string }{
	{paletteFamilyBase, "base"},
	{paletteFamilyImageboard, "imageboards"},
	{paletteFamilySistemas, "sistemas"},
	{paletteFamily2000, "2000s"},
}

// paletas es el catálogo de temas; "azul" es el default de @theme. Cada id
// tiene sus bloques .tema-{id} y .tema-{id}.dark en input.css (ADR-34);
// sistemas y 2000s suman además una piel decorativa (ADR-36, ADR-37).
var paletas = []Palette{
	{"azul", "azul", "el default del sitio", paletteFamilyBase},
	{"yotsuba", "yotsuba", "el clásico crema de 4chan", paletteFamilyImageboard},
	{"burichan", "burichan", "periwinkle de imageboard", paletteFamilyImageboard},
	{"futaba", "futaba", "rosa de 2chan, la cuna del formato", paletteFamilyImageboard},
	{"aqua", "aqua", "mac os x: escritorio azul, pinstripes y gel", paletteFamilySistemas},
	{"aluminio", "aluminio", "panther y leopard: aluminio cepillado y brillo", paletteFamilySistemas},
	{"luna", "windows xp", "luna: barra azul, crema y controles beige", paletteFamilySistemas},
	{"aero", "aero", "vista y 7: vidrio, aurora verde y brillo", paletteFamilySistemas},
	{"noventa", "windows 9x", "escritorio teal y biseles", paletteFamilySistemas},
	{"frutiger", "frutiger aero", "vidrio, cielo y brillos de los 2000", paletteFamily2000},
	{"cromo", "cromo y2k", "metal pulido, biseles y filos plateados", paletteFamily2000},
}

// PaletteGroup es una familia del catálogo tal como la lista /settings.
type PaletteGroup struct {
	Label    string
	Palettes []Palette
}

// paletteGroups arma las familias en el orden de paletteFamilies, sin grupos
// vacíos. El orden dentro de cada grupo sigue el del catálogo.
func paletteGroups() []PaletteGroup {
	groups := make([]PaletteGroup, 0, len(paletteFamilies))
	for _, f := range paletteFamilies {
		g := PaletteGroup{Label: f.Label}
		for _, p := range paletas {
			if p.Family == f.Key {
				g.Palettes = append(g.Palettes, p)
			}
		}
		if len(g.Palettes) > 0 {
			groups = append(groups, g)
		}
	}
	return groups
}

// paletteIDs son los ids válidos de paleta (allowlist de la cookie y del POST).
func paletteIDs() []string {
	ids := make([]string, len(paletas))
	for i, p := range paletas {
		ids[i] = p.ID
	}
	return ids
}

// perPageOptions son los tamaños de página ofrecidos en /settings; el default
// sigue siendo feedLimit.
var perPageOptions = []int{feedLimit, 30, 50}

// Tabs de /settings, como en el resto del tablón: las tres últimas piden
// sesión (cuenta, avisos y privacidad).
const (
	settingsTabApariencia = "apariencia"
	settingsTabLectura    = "lectura"
	settingsTabCuenta     = "cuenta"
	settingsTabAvisos     = "avisos"
	settingsTabPrivacidad = "privacidad"
)

var settingsTabs = []struct{ Key, Label string }{
	{settingsTabApariencia, "apariencia"},
	{settingsTabLectura, "lectura"},
	{settingsTabCuenta, "cuenta"},
	{settingsTabAvisos, "avisos"},
	{settingsTabPrivacidad, "privacidad"},
}

func isSettingsTab(key string) bool {
	for _, t := range settingsTabs {
		if t.Key == key {
			return true
		}
	}
	return false
}

// settingsTabNeedsLogin indica si la tab es de cuenta (solo con sesión).
func settingsTabNeedsLogin(key string) bool {
	switch key {
	case settingsTabCuenta, settingsTabAvisos, settingsTabPrivacidad:
		return true
	}
	return false
}

// settingsTabsFor arma las tabs visibles para el usuario (las de cuenta solo
// con sesión), marcando la activa.
func settingsTabsFor(u *models.User, active string) []TabLink {
	tabs := make([]TabLink, 0, len(settingsTabs))
	for _, t := range settingsTabs {
		if settingsTabNeedsLogin(t.Key) && u == nil {
			continue
		}
		tabs = append(tabs, TabLink{
			Key:    t.Key,
			Label:  t.Label,
			URL:    "/settings?tab=" + t.Key,
			Active: t.Key == active,
		})
	}
	return tabs
}

// presentationPref describe una preferencia del dispositivo: el campo del
// formulario, la cookie donde vive, su default y los valores válidos.
type presentationPref struct {
	field  string
	cookie string
	def    string
	valid  []string
}

// presentationPrefs es la tabla de preferencias del dispositivo. El formulario
// de /settings envía solo las de su tab: lo que no llega, no se toca.
var presentationPrefs = []presentationPref{
	{"tema", paletteCookie, paletteDefault, paletteIDs()},
	{"theme", modeCookie, modeAuto, []string{modeAuto, modeLight, modeDark}},
	{"densidad", densityCookie, densidadComoda, []string{densidadComoda, densidadCompacta}},
	{"ancho", widthCookie, anchoFijo, []string{anchoFijo, anchoFluido}},
	{"fuente", fontCookie, fuenteBase, []string{fuenteChica, fuenteBase, fuenteGrande}},
	{"links", linksCookie, prefSi, []string{prefSi, prefNo}},
	{"imagenes", imagesCookie, prefSi, []string{prefSi, prefNo}},
	{"rails", railsCookie, prefSi, []string{prefSi, prefNo}},
	{"historial", historyCookie, prefSi, []string{prefSi, prefNo}},
	{"cita", quoteCookie, prefSi, []string{prefSi, prefNo}},
	{"tab", tabCookie, tabDefault, feedTabs},
	{"por_pagina", perPageCookie, strconv.Itoa(feedLimit), perPageValues()},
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
	return choiceOf(r, paletteCookie, paletteDefault, paletteIDs()...)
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
		Secure:   s.isHTTPS(r),
		MaxAge:   prefMaxAge,
	})
}

// handleSettingsForm resuelve la tab pedida y renderiza el panel (layout
// tablón, con rails). Las tabs de cuenta piden sesión; una tab inexistente es
// 404, como en el perfil.
func (s *Server) handleSettingsForm(w http.ResponseWriter, r *http.Request) {
	tab := r.URL.Query().Get("tab")
	if tab == "" {
		tab = settingsTabApariencia
	}
	if !isSettingsTab(tab) {
		s.notFound(w, r)
		return
	}
	if settingsTabNeedsLogin(tab) && ctxUser(r) == nil {
		loginRedirect(w, r)
		return
	}
	data, err := s.settingsPage(r, tab)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	s.render(w, r, "settings", data, http.StatusOK)
}

// handleSettingsSave guarda las preferencias de presentación que llegaron en
// el POST (una tab completa) y vuelve a esa misma tab.
func (s *Server) handleSettingsSave(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "formulario inválido", http.StatusBadRequest)
		return
	}
	for _, p := range presentationPrefs {
		if _, ok := r.PostForm[p.field]; !ok {
			continue
		}
		s.setPrefCookie(w, r, p.cookie, formChoice(r, p.field, p.def, p.valid...))
	}
	// Apagar el historial además lo borra: la preferencia es "no guardar", no
	// solo "no mostrar" (ADR-35).
	if _, ok := r.PostForm["historial"]; ok && formChoice(r, "historial", prefSi, prefSi, prefNo) == prefNo {
		s.clearRecentCookie(w, r)
	}
	tab := r.URL.Query().Get("tab")
	if !isSettingsTab(tab) {
		tab = settingsTabApariencia
	}
	http.Redirect(w, r, "/settings?tab="+tab, http.StatusSeeOther)
}

// handleSettingsHistoryClear borra la cookie de últimos visitados.
func (s *Server) handleSettingsHistoryClear(w http.ResponseWriter, r *http.Request) {
	s.clearRecentCookie(w, r)
	http.Redirect(w, r, "/settings?tab="+settingsTabLectura, http.StatusSeeOther)
}

// clearRecentCookie borra la cookie de últimos visitados.
func (s *Server) clearRecentCookie(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:     recentCookie,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   s.isHTTPS(r),
		MaxAge:   -1,
	})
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
