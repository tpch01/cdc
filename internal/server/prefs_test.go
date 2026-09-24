package server_test

import (
	"fmt"
	stdhttp "net/http"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"cdc/internal/models"
)

// prefsPost guarda el formulario de presentación de /settings.
func prefsPost(t *testing.T, c *stdhttp.Client, ts string, vals url.Values) *stdhttp.Response {
	t.Helper()
	res, err := c.PostForm(ts+"/settings", withCSRF(t, c, ts, vals))
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusSeeOther {
		t.Fatalf("guardar ajustes: status=%d", res.StatusCode)
	}
	return res
}

func postPath(id uint) string {
	return "/posts/" + strconv.FormatUint(uint64(id), 10)
}

func TestPrefsTabsPerSection(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	u := models.User{Username: "temero", PasswordHash: mustHash(t, "clave12345"), Bio: "hola", CreatedAt: models.Now()}
	if err := gdb.Create(&u).Error; err != nil {
		t.Fatal(err)
	}
	loginAs(t, c, ts, "temero", "clave12345")

	cases := []struct {
		tab     string
		want    []string
		notWant []string
	}{
		{"apariencia", []string{"paleta", "densidad"}, []string{"posts por página", "guardar bio"}},
		{"lectura", []string{"posts por página", "precargar la cita"}, []string{"paleta", "guardar bio"}},
		{"cuenta", []string{"guardar bio", "descargar mis datos"}, []string{"paleta", "guardar avisos"}},
		{"avisos", []string{"guardar avisos"}, []string{"paleta", "guardar bio"}},
		{"privacidad", []string{"guardar privacidad", "bloqueados"}, []string{"paleta", "guardar avisos"}},
	}
	for _, tc := range cases {
		html := getBody(t, c, ts+"/settings?tab="+tc.tab)
		for _, want := range tc.want {
			if !strings.Contains(html, want) {
				t.Fatalf("tab %s debería mostrar %q", tc.tab, want)
			}
		}
		for _, bad := range tc.notWant {
			if strings.Contains(html, bad) {
				t.Fatalf("tab %s no debería mostrar %q", tc.tab, bad)
			}
		}
	}

	res, err := c.Get(ts + "/settings?tab=inventada")
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusNotFound {
		t.Fatalf("una tab inexistente debería dar 404, status=%d", res.StatusCode)
	}
}

func TestPrefsPartialSaveKeepsOtherTabs(t *testing.T) {
	s, _ := newTestServer(t)
	c, ts := newClient(t, s)

	// Cada tab guarda solo lo suyo: lo que no viaja no se toca.
	prefsPost(t, c, ts, url.Values{"densidad": {"compacta"}})
	prefsPost(t, c, ts, url.Values{"por_pagina": {"30"}})

	html := getBody(t, c, ts+"/settings?tab=apariencia")
	if !strings.Contains(html, `data-densidad="compacta"`) {
		t.Fatal("la densidad guardada desde apariencia debería persistir")
	}
	html = getBody(t, c, ts+"/settings?tab=lectura")
	if !strings.Contains(html, `"por_pagina" value="30" checked`) {
		t.Fatal("el tamaño de página guardado desde lectura debería persistir")
	}
}

func TestPrefsDefaultsInHTML(t *testing.T) {
	s, _ := newTestServer(t)
	c, ts := newClient(t, s)
	html := getBody(t, c, ts+"/")
	for _, want := range []string{
		`data-densidad="comoda"`,
		`data-ancho="fijo"`,
		`data-fuente="13"`,
		`data-links="si"`,
		`data-imagenes="si"`,
		`data-rails="si"`,
	} {
		if !strings.Contains(html, want) {
			t.Fatalf("el html por defecto debería exponer %s", want)
		}
	}
}

func TestPrefsSaveAndRender(t *testing.T) {
	s, _ := newTestServer(t)
	c, ts := newClient(t, s)
	res := prefsPost(t, c, ts, url.Values{
		"densidad":   {"compacta"},
		"ancho":      {"fluido"},
		"fuente":     {"15"},
		"links":      {"no"},
		"imagenes":   {"no"},
		"rails":      {"no"},
		"historial":  {"no"},
		"tab":        {"destacados"},
		"cita":       {"no"},
		"por_pagina": {"30"},
	})
	wantCookies := map[string]string{
		"cdc_densidad":   "compacta",
		"cdc_ancho":      "fluido",
		"cdc_fuente":     "15",
		"cdc_links":      "no",
		"cdc_imagenes":   "no",
		"cdc_rails":      "no",
		"cdc_historial":  "no",
		"cdc_tab":        "destacados",
		"cdc_cita":       "no",
		"cdc_por_pagina": "30",
	}
	for name, want := range wantCookies {
		if got := cookieValue(res, name); got != want {
			t.Fatalf("%s: cookie debería ser %q, es %q", name, want, got)
		}
	}

	html := getBody(t, c, ts+"/")
	for _, want := range []string{
		`data-densidad="compacta"`,
		`data-ancho="fluido"`,
		`data-fuente="15"`,
		`data-links="no"`,
		`data-imagenes="no"`,
		`data-rails="no"`,
		`tab-active">destacados`,
	} {
		if !strings.Contains(html, want) {
			t.Fatalf("tras guardar, el html debería contener %s", want)
		}
	}
}

func TestPrefsInvalidFallBack(t *testing.T) {
	s, _ := newTestServer(t)
	c, ts := newClient(t, s)
	res := prefsPost(t, c, ts, url.Values{
		"densidad":   {"apretada"},
		"ancho":      {"gigante"},
		"fuente":     {"99"},
		"links":      {"quizás"},
		"imagenes":   {"123"},
		"rails":      {"tal vez"},
		"historial":  {"siempre"},
		"tab":        {"inventado"},
		"cita":       {"nunca"},
		"por_pagina": {"999"},
	})
	wantCookies := map[string]string{
		"cdc_densidad":   "comoda",
		"cdc_ancho":      "fijo",
		"cdc_fuente":     "13",
		"cdc_links":      "si",
		"cdc_imagenes":   "si",
		"cdc_rails":      "si",
		"cdc_historial":  "si",
		"cdc_tab":        "recientes",
		"cdc_cita":       "si",
		"cdc_por_pagina": "20",
	}
	for name, want := range wantCookies {
		if got := cookieValue(res, name); got != want {
			t.Fatalf("%s: un valor inválido debería caer a %q, es %q", name, want, got)
		}
	}
}

func TestPrefsSiguiendoFallsBackAnonymous(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	au := seedUser(t, gdb, "autor")
	seedPost(t, gdb, au, "short", "", "un post", 1, 0)

	prefsPost(t, c, ts, url.Values{"tab": {"siguiendo"}})

	html := getBody(t, c, ts+"/")
	if !strings.Contains(html, `tab-active">recientes`) {
		t.Fatal("sin sesión la preferencia siguiendo debería caer a recientes")
	}
	if !strings.Contains(html, "un post") {
		t.Fatal("el feed debería mostrar los posts recientes")
	}
}

func TestPrefsPerPage(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	au := seedUser(t, gdb, "autor")
	for i := 0; i < 22; i++ {
		seedPost(t, gdb, au, "short", "", fmt.Sprintf("post %02d", i), 22-i, 0)
	}

	prefsPost(t, c, ts, url.Values{"por_pagina": {"30"}})
	html := getBody(t, c, ts+"/")
	// Con 30 por página los 22 posts entran en la primera: no hay pager de 2.
	if strings.Contains(html, "pagina=2") {
		t.Fatal("con 30 por página no debería haber segunda página")
	}
	if !strings.Contains(html, "post 00") {
		t.Fatal("la primera página debería incluir el post más viejo")
	}

	// La cookie inválida cae al default (20): 22 posts vuelven a paginar.
	prefsPost(t, c, ts, url.Values{"por_pagina": {"80"}})
	html = getBody(t, c, ts+"/")
	if !strings.Contains(html, "pagina=2") {
		t.Fatal("con el default de 20 debería haber segunda página")
	}
}

func TestPrefsHistoryClear(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	au := seedUser(t, gdb, "autor")
	pid := seedPost(t, gdb, au, "short", "", "un post", 1, 0)

	// Visitar el post deja la cookie de últimos visitados.
	res, err := c.Get(ts + postPath(pid))
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()

	res, err = c.PostForm(ts+"/settings/historial", withCSRF(t, c, ts, nil))
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusSeeOther {
		t.Fatalf("limpiar historial: status=%d", res.StatusCode)
	}
	ck := cookieNamed(res, "cdc_recent")
	if ck == nil || ck.MaxAge >= 0 {
		t.Fatalf("limpiar historial debería borrar cdc_recent, cookie=%+v", ck)
	}
}

func TestPrefsHistoryOffDoesNotRecord(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	au := seedUser(t, gdb, "autor")
	pid := seedPost(t, gdb, au, "short", "", "un post", 1, 0)

	prefsPost(t, c, ts, url.Values{"historial": {"no"}})

	res, err := c.Get(ts + postPath(pid))
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if ck := cookieNamed(res, "cdc_recent"); ck != nil {
		t.Fatalf("con el historial apagado no debería grabarse cdc_recent, cookie=%+v", ck)
	}
}

func TestPrefsHistoryOffClearsSaved(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	au := seedUser(t, gdb, "autor")
	pid := seedPost(t, gdb, au, "short", "", "un post", 1, 0)

	// Visitar el post deja la cookie; apagar el historial la borra.
	if res, err := c.Get(ts + postPath(pid)); err != nil {
		t.Fatal(err)
	} else {
		res.Body.Close()
	}
	res := prefsPost(t, c, ts, url.Values{"historial": {"no"}})
	ck := cookieNamed(res, "cdc_recent")
	if ck == nil || ck.MaxAge >= 0 {
		t.Fatalf("apagar el historial debería borrar cdc_recent, cookie=%+v", ck)
	}
}

func TestPrefsQuoteOff(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	u := models.User{Username: "temero", PasswordHash: mustHash(t, "clave12345"), CreatedAt: models.Now()}
	if err := gdb.Create(&u).Error; err != nil {
		t.Fatal(err)
	}
	token := loginAs(t, c, ts, "temero", "clave12345")
	pid := seedPost(t, gdb, u.ID, "short", "", "un post", 1, 0)
	comment := models.Comment{PostID: pid, AuthorID: u.ID, Content: "un comentario", CreatedAt: models.Now()}
	if err := gdb.Create(&comment).Error; err != nil {
		t.Fatal(err)
	}

	quote := "&gt;&gt;" + strconv.FormatUint(uint64(comment.ID), 10)
	reply := "?reply=" + strconv.FormatUint(uint64(comment.ID), 10)
	html := getBody(t, c, ts+postPath(pid)+reply)
	if !strings.Contains(html, quote) {
		t.Fatal("por defecto la cita debería venir precargada")
	}

	prefsPost(t, c, ts, url.Values{"cita": {"no"}, "csrf": {token}})
	html = getBody(t, c, ts+postPath(pid)+reply)
	if strings.Contains(html, "<textarea name=\"content\" rows=\"4\" maxlength=\"1000\" placeholder=\"responder…\" class=\"field mb-1\">"+quote) {
		t.Fatal("con la cita apagada el textarea no debería precargar la cita")
	}
	if !strings.Contains(html, "respondiendo al comentario No.") {
		t.Fatal("sin cita precargada el comentario sigue siendo respuesta")
	}
}
