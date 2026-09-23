package server_test

import (
	"io"
	stdhttp "net/http"
	"net/url"
	"regexp"
	"strings"
	"testing"

	"cdc/internal/models"
	app "cdc/internal/server"
)

func TestSettingsGETShowsPaletteAndMode(t *testing.T) {
	s, _ := newTestServer(t)
	c, ts := newClient(t, s)
	res, err := c.Get(ts + "/settings")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusOK {
		t.Fatalf("settings: status=%d", res.StatusCode)
	}
	if !strings.Contains(string(body), "paleta") || !strings.Contains(string(body), "modo") {
		t.Fatal("la página de settings debería mostrar paleta y modo")
	}
	if !strings.Contains(string(body), `value="auto" checked`) {
		t.Fatal("sin cookie el modo debería ser auto")
	}
	if !strings.Contains(string(body), `value="azul" checked`) {
		t.Fatal("sin cookie el tema debería ser azul")
	}
	if !strings.Contains(string(body), `data-tema="azul"`) {
		t.Fatal("el html debería exponer data-tema=azul por defecto")
	}
	if !strings.Contains(string(body), `data-theme="auto"`) {
		t.Fatal("el html debería exponer data-theme=auto por defecto")
	}
}

func TestSettingsPOSTSetsCookie(t *testing.T) {
	s, _ := newTestServer(t)
	c, ts := newClient(t, s)
	res, err := c.PostForm(ts+"/settings", withCSRF(t, c, ts, map[string][]string{
		"theme": {"oscuro"},
		"tema":  {"yotsuba"},
	}))
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusSeeOther {
		t.Fatalf("guardar settings: status=%d", res.StatusCode)
	}
	if loc := res.Header.Get("Location"); loc != "/settings?tab=apariencia" {
		t.Fatalf("tras guardar debería volver a la tab de apariencia, Location=%q", loc)
	}
	cookies := map[string]string{}
	for _, ck := range res.Cookies() {
		cookies[ck.Name] = ck.Value
	}
	if cookies["cdc_theme"] != "oscuro" {
		t.Fatalf("la cookie de modo debería ser oscuro, es %q", cookies["cdc_theme"])
	}
	if cookies["cdc_tema"] != "yotsuba" {
		t.Fatalf("la cookie de tema debería ser yotsuba, es %q", cookies["cdc_tema"])
	}

	res, _ = c.Get(ts + "/settings")
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if !strings.Contains(string(body), `value="oscuro" checked`) {
		t.Fatal("el modo guardado debería quedar marcado")
	}
	if !strings.Contains(string(body), `value="yotsuba" checked`) {
		t.Fatal("el tema guardado debería quedar marcado")
	}
	if !strings.Contains(string(body), `data-theme="oscuro"`) {
		t.Fatal("el html debería exponer data-theme=oscuro")
	}
	if !strings.Contains(string(body), `data-tema="yotsuba"`) {
		t.Fatal("el html debería exponer data-tema=yotsuba")
	}
}

func TestSettingsPOSTInvalidFallsBack(t *testing.T) {
	s, _ := newTestServer(t)
	c, ts := newClient(t, s)
	res, err := c.PostForm(ts+"/settings", withCSRF(t, c, ts, map[string][]string{
		"theme": {"morado"},
		"tema":  {"neon"},
	}))
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusSeeOther {
		t.Fatalf("guardar settings inválido: status=%d", res.StatusCode)
	}
	cookies := map[string]string{}
	for _, ck := range res.Cookies() {
		cookies[ck.Name] = ck.Value
	}
	if cookies["cdc_theme"] != "auto" {
		t.Fatalf("modo inválido debería caer a auto, es %q", cookies["cdc_theme"])
	}
	if cookies["cdc_tema"] != "azul" {
		t.Fatalf("tema inválido debería caer a azul, es %q", cookies["cdc_tema"])
	}
}

func TestSettingsWorksAnonymous(t *testing.T) {
	s, _ := newTestServer(t)
	c, ts := newClient(t, s)
	res, err := c.PostForm(ts+"/settings", withCSRF(t, c, ts, map[string][]string{
		"theme": {"claro"},
		"tema":  {"yotsuba"},
	}))
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusSeeOther {
		t.Fatalf("settings anónimo: status=%d", res.StatusCode)
	}
}

func TestSettingsAllPalettesValid(t *testing.T) {
	s, _ := newTestServer(t)
	c, ts := newClient(t, s)
	html := getBody(t, c, ts+"/settings")
	for _, tema := range paletteIDsFromPage(t, html) {
		res, err := c.PostForm(ts+"/settings", withCSRF(t, c, ts, map[string][]string{"tema": {tema}}))
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != stdhttp.StatusSeeOther {
			t.Fatalf("guardar tema %s: status=%d", tema, res.StatusCode)
		}
		if got := cookieValue(res, "cdc_tema"); got != tema {
			t.Fatalf("tema %s: cookie debería ser %q, es %q", tema, tema, got)
		}
	}
}

func TestSettingsShowsAllPalettes(t *testing.T) {
	s, _ := newTestServer(t)
	c, ts := newClient(t, s)
	html := getBody(t, c, ts+"/settings")
	if len(paletteIDsFromPage(t, html)) < 8 {
		t.Fatal("el catálogo debería ofrecer al menos 8 temas")
	}
	// Cada tema se muestra con su nombre y una línea de concepto.
	for _, want := range []string{
		"el clásico crema de 4chan",
		"fósforo verde, todo mono",
		"papel sepia con serifas",
	} {
		if !strings.Contains(html, want) {
			t.Fatalf("la página de settings debería describir el tema: %q", want)
		}
	}
}

// TestPalettesHaveCSS cuida el contrato entre la lista de Go y las reglas CSS:
// cada id listado en /settings necesita su bloque claro y su bloque oscuro.
func TestPalettesHaveCSS(t *testing.T) {
	s, _ := newTestServer(t)
	c, ts := newClient(t, s)
	html := getBody(t, c, ts+"/settings")
	// Sin espacios: style.css se sirve minificado y las reglas quedan pegadas.
	css := strings.ReplaceAll(getBody(t, c, ts+"/static/css/style.css"), " ", "")
	for _, tema := range paletteIDsFromPage(t, html) {
		claro := ".tema-" + tema + "{"
		oscuro := ".tema-" + tema + ".dark{"
		if tema == "azul" {
			// El oscuro de azul es el bloque base .dark (ADR-12).
			oscuro = ".dark{"
		}
		for _, regla := range []string{claro, oscuro} {
			if !strings.Contains(css, regla) {
				t.Fatalf("el CSS debería definir la regla %q", regla)
			}
		}
	}
	// Los temas de color retirados no vuelven por la puerta de atrás.
	for _, viejo := range []string{"verde", "morado", "rojo", "rosa", "gris", "cafe", "naranja"} {
		if strings.Contains(css, ".tema-"+viejo+"{") {
			t.Fatalf("el CSS no debería conservar el tema viejo %s", viejo)
		}
	}
}

// TestSettingsRemovedPaletteFallsBack documenta la retirada del catálogo viejo:
// una cookie o un POST con un id retirado cae al default sin migración.
func TestSettingsRemovedPaletteFallsBack(t *testing.T) {
	s, _ := newTestServer(t)
	c, ts := newClient(t, s)
	res, err := c.PostForm(ts+"/settings", withCSRF(t, c, ts, map[string][]string{"tema": {"cafe"}}))
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if got := cookieValue(res, "cdc_tema"); got != "azul" {
		t.Fatalf("un tema retirado debería caer a azul, es %q", got)
	}
}

func TestSettingsOnlyPaletteWithoutMode(t *testing.T) {
	s, _ := newTestServer(t)
	c, ts := newClient(t, s)
	res, err := c.PostForm(ts+"/settings", withCSRF(t, c, ts, map[string][]string{
		"tema": {"vino"},
	}))
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	cookies := map[string]string{}
	for _, ck := range res.Cookies() {
		cookies[ck.Name] = ck.Value
	}
	if cookies["cdc_tema"] != "vino" {
		t.Fatalf("la cookie de tema debería ser vino, es %q", cookies["cdc_tema"])
	}
	// Lo que no viaja en el POST no se toca: el modo sigue en su default.
	if got := cookies["cdc_theme"]; got != "" {
		t.Fatalf("sin modo en el formulario no debería tocarse la cookie, es %q", got)
	}
	html := getBody(t, c, ts+"/settings")
	if !strings.Contains(html, `data-theme="auto"`) {
		t.Fatal("el modo efectivo debería seguir siendo auto")
	}
}

func TestSettingsLoggedInSave(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	gdb.Create(&models.User{Username: "temero", PasswordHash: mustHash(t, "clave12345"), CreatedAt: models.Now()})
	token := loginAs(t, c, ts, "temero", "clave12345")

	res, err := c.PostForm(ts+"/settings", map[string][]string{
		"theme": {"oscuro"},
		"tema":  {"tomorrow"},
		"csrf":  {token},
	})
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusSeeOther {
		t.Fatalf("guardar logueado: status=%d", res.StatusCode)
	}
	if got := cookieValue(res, "cdc_tema"); got != "tomorrow" {
		t.Fatalf("la cookie de tema debería ser tomorrow, es %q", got)
	}

	res, err = c.PostForm(ts+"/settings", map[string][]string{
		"theme": {"claro"},
		"tema":  {"azul"},
		"csrf":  {"invalido"},
	})
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusForbidden {
		t.Fatalf("csrf inválido debería dar 403, status=%d", res.StatusCode)
	}
	if got := cookieValue(res, "cdc_tema"); got != "" {
		t.Fatalf("con csrf inválido no debería setear cookies, cdc_tema=%q", got)
	}
}

func TestSettingsCookieFlags(t *testing.T) {
	s, _ := newTestServer(t)
	c, ts := newClient(t, s)
	res, err := c.PostForm(ts+"/settings", withCSRF(t, c, ts, map[string][]string{
		"theme": {"claro"},
		"tema":  {"pergamino"},
	}))
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	for _, name := range []string{"cdc_tema", "cdc_theme"} {
		ck := cookieNamed(res, name)
		if ck == nil {
			t.Fatalf("falta la cookie %s", name)
		}
		if ck.Path != "/" || !ck.HttpOnly || ck.SameSite != stdhttp.SameSiteLaxMode || ck.MaxAge != 365*24*3600 || ck.Secure {
			t.Fatalf("%s: flags inesperados (path=%q httpOnly=%v sameSite=%v maxAge=%d secure=%v)",
				name, ck.Path, ck.HttpOnly, ck.SameSite, ck.MaxAge, ck.Secure)
		}
	}
}

func TestSettingsSecureCookieOnHTTPS(t *testing.T) {
	// X-Forwarded-Proto solo cuenta con TrustProxy (ADR-13 extendido).
	s, _ := newTestServerWith(t, app.Options{TrustProxy: true})
	c, ts := newClient(t, s)
	vals := withCSRF(t, c, ts, url.Values{"theme": {"claro"}, "tema": {"azul"}})
	req, _ := stdhttp.NewRequest("POST", ts+"/settings", strings.NewReader(vals.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("X-Forwarded-Proto", "https")
	res, err := c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusSeeOther {
		t.Fatalf("guardar bajo HTTPS: status=%d", res.StatusCode)
	}
	for _, ck := range res.Cookies() {
		if !ck.Secure {
			t.Fatalf("bajo X-Forwarded-Proto=https la cookie %s debería ser Secure", ck.Name)
		}
	}
}

// paletteRadio captura los ids del catálogo tal como los lista /settings.
var paletteRadio = regexp.MustCompile(`name="tema" value="([a-z]+)"`)

// paletteIDsFromPage extrae los ids de paleta del formulario de /settings: los
// tests siguen al catálogo sin repetir la lista a mano.
func paletteIDsFromPage(t *testing.T, html string) []string {
	t.Helper()
	matches := paletteRadio.FindAllStringSubmatch(html, -1)
	if len(matches) == 0 {
		t.Fatal("la página de settings no lista paletas")
	}
	ids := make([]string, 0, len(matches))
	for _, m := range matches {
		ids = append(ids, m[1])
	}
	return ids
}

func cookieValue(res *stdhttp.Response, name string) string {
	if ck := cookieNamed(res, name); ck != nil {
		return ck.Value
	}
	return ""
}

func cookieNamed(res *stdhttp.Response, name string) *stdhttp.Cookie {
	for _, ck := range res.Cookies() {
		if ck.Name == name {
			return ck
		}
	}
	return nil
}
