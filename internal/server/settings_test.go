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
		"vidrio, cielo y brillos de los 2000",
		"metal pulido, biseles y filos plateados",
		"mac os x: escritorio azul, pinstripes y gel",
		"panther y leopard: aluminio cepillado y brillo",
		"luna: barra azul, crema y controles beige",
		"vista y 7: vidrio, aurora verde y brillo",
		"escritorio teal y biseles",
	} {
		if !strings.Contains(html, want) {
			t.Fatalf("la página de settings debería describir el tema: %q", want)
		}
	}
}

// TestSettingsGroupsPalettes cuida que el catálogo crecido siga agrupado por
// familia en el formulario.
func TestSettingsGroupsPalettes(t *testing.T) {
	s, _ := newTestServer(t)
	c, ts := newClient(t, s)
	html := getBody(t, c, ts+"/settings")
	for _, label := range []string{"base", "imageboards", "sistemas", "2000s"} {
		if !strings.Contains(html, ">"+label+"</p>") {
			t.Errorf("el formulario debería mostrar la familia %q", label)
		}
	}
	if got := len(paletteIDsFromPage(t, html)); got < 11 {
		t.Fatalf("el catálogo agrupado debería listar al menos 11 temas, lista %d", got)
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
	// Los temas retirados no vuelven por la puerta de atrás.
	for _, viejo := range []string{
		"verde", "morado", "rojo", "rosa", "gris", "cafe", "naranja",
		"tomorrow", "photon", "terminal", "pergamino", "vino",
	} {
		if strings.Contains(css, ".tema-"+viejo+"{") {
			t.Fatalf("el CSS no debería conservar el tema viejo %s", viejo)
		}
	}
}

// TestThemeSkinsHaveCSS cuida las pieles decorativas: además de los tokens,
// sistemas y 2000s visten los componentes con variables propias, en claro y
// oscuro. Las reglas van scopeadas para no tocar al resto del catálogo.
func TestThemeSkinsHaveCSS(t *testing.T) {
	s, _ := newTestServer(t)
	c, ts := newClient(t, s)
	css := strings.ReplaceAll(getBody(t, c, ts+"/static/css/style.css"), " ", "")

	for _, want := range []string{
		"--frutiger-panel:",
		"--frutiger-campo:",
		"--frutiger-activo:",
		".tema-frutiger body",
		".tema-frutiger.dark body",
		"--cromo-metal:",
		"--cromo-activo:",
		"--cromo-logo:",
		".tema-cromo body",
		".tema-cromo.dark body",
		"--aqua-panel:",
		"--aqua-activo:",
		"--aqua-boton:",
		".tema-aqua body",
		".tema-aqua.dark body",
		"--alu-panel:",
		"--alu-activo:",
		"--alu-barra:",
		".tema-aluminio body",
		".tema-aluminio.dark body",
		"--luna-barra:",
		"--luna-activo:",
		"--luna-verde:",
		"--luna-verde-primario:",
		".tema-luna body",
		".tema-luna.dark body",
		"--vista-panel:",
		"--vista-activo:",
		".tema-aero body",
		".tema-aero.dark body",
		"--noventa-brillo:",
		".tema-noventa body",
		".tema-noventa.dark body",
		".muestra.tema-frutiger",
		".muestra.tema-cromo",
		".muestra.tema-aqua",
		".muestra.tema-luna",
		".muestra.tema-aero",
		".muestra.tema-noventa",
		"--select-arrow:",
		"background-image:var(--select-arrow)",
		"--aqua-campo:",
		".tema-aqua .tabs",
		".tema-aqua .kind-radio",
		"--alu-campo:",
		".tema-aluminio .sidebar-card",
		".tema-aluminio .kind-radio",
		"--luna-campo:",
		".tema-luna .site-header .logo",
		".tema-luna .sidebar-card",
		".tema-luna .kind-radio",
		".tema-luna.dark .tab-active",
		"--vista-campo:",
		".tema-aero .kind-radio",
		"--noventa-campo:",
		".tema-noventa .kind-radio",
		".tema-noventa :focus-visible",
	} {
		if !strings.Contains(css, strings.ReplaceAll(want, " ", "")) {
			t.Errorf("style.css debería contener %q", want)
		}
	}
	// Los controles de ventana decorativos se retiraron de todos los temas.
	for _, viejo := range []string{
		"--alu-luces:", "--luna-ventana:", "--vista-ventana:",
		".tema-aluminio .page-head-bar:before",
		".tema-luna .page-head-bar:after",
		".tema-aero .page-head-bar:after",
		".tema-noventa .page-head-bar:after",
	} {
		if strings.Contains(css, strings.ReplaceAll(viejo, " ", "")) {
			t.Errorf("style.css no debería conservar %q", viejo)
		}
	}
}

// TestAquaLightChrome cuida el acabado del modo claro de aqua: pinstripes en
// escala de grises y botones de gel con gloss compartido con el oscuro.
func TestAquaLightChrome(t *testing.T) {
	s, _ := newTestServer(t)
	c, ts := newClient(t, s)
	css := strings.ReplaceAll(getBody(t, c, ts+"/static/css/style.css"), " ", "")

	light := cssBlock(css, ".tema-aqua")
	for _, viejo := range []string{"#d8e6f2", "#e7f0f8", "#d5e4f0", "#f3f8fc", "#a3b8cc"} {
		if strings.Contains(light, viejo) {
			t.Errorf("los pinstripes de aqua claro no deberían conservar el azul %s", viejo)
		}
	}
	for _, want := range []string{
		"--aqua-panel:#fff",
		"--aqua-campo:#fff",
		"--aqua-borde:#b3b3b3",
		"--aqua-borde-boton:#6b6b6b",
		"--color-borde:#b3b3b3",
		"--aqua-barra:repeating-linear-gradient(0deg,#fff",
		"#e2e2e2",
	} {
		if !strings.Contains(light, want) {
			t.Errorf("la barra de aqua claro debería contener %q", want)
		}
	}
	if strings.Contains(css, ".tema-aqua .page-head-bar:before") {
		t.Error("aqua no debería mostrar semáforos en la cabecera")
	}
	for _, want := range []string{
		".tema-aqua .tabs{background:var(--aqua-barra)",
		".tema-aqua footer nav[aria-label=principal] a",
		".tema-aqua footer nav[aria-label=principal] a:after",
		".tema-aqua.nav-link:after",
		".tema-aqua.btn:after",
		".tema-aqua.vote-btn:after",
		".tema-aqua.icon-btn:after",
		"mix-blend-mode:color-dodge",
	} {
		if !strings.Contains(css, strings.ReplaceAll(want, " ", "")) {
			t.Errorf("style.css debería contener %q", want)
		}
	}
}

// TestAluminioChrome cuida el metal del chrome, los paneles blancos y los
// botones de gel con esquinas suaves.
func TestAluminioChrome(t *testing.T) {
	s, _ := newTestServer(t)
	c, ts := newClient(t, s)
	css := strings.ReplaceAll(getBody(t, c, ts+"/static/css/style.css"), " ", "")

	light := cssBlock(css, ".tema-aluminio")
	for _, want := range []string{
		`--alu-metal:url("data:image/svg+xml`,
		"feTurbulence",
		"--alu-barra:var(--alu-metal)",
		"--alu-panel:#fff",
		"--alu-radio-boton:.25rem",
		"--alu-boton:linear-gradient(180deg,#c5c5c5",
		"--alu-activo:linear-gradient(180deg,#0342b9",
	} {
		if !strings.Contains(light, want) {
			t.Errorf("el bloque claro de aluminio debería contener %q", want)
		}
	}
	for _, want := range []string{
		".tema-aluminio body{background-color:#adb2b6;background-image:var(--alu-metal);background-repeat:repeat;background-size:512px512px}",
		".tema-aluminio .site-header,.tema-aluminio footer{background-color:#adb2b6;background-image:var(--alu-barra);box-shadow:none;background-repeat:repeat;background-size:512px512px;border:0}",
		".tema-aluminio .page-head-bar{background:var(--alu-panel)",
		".tema-aluminio .tabs,.tema-aluminio .sidebar-card{background:var(--alu-panel)",
		"border-radius:var(--alu-radio-boton)",
		".tema-aluminio.btn:after",
		".tema-aluminio footer nav[aria-label=principal] a",
		"mix-blend-mode:color-dodge",
	} {
		if !strings.Contains(css, strings.ReplaceAll(want, " ", "")) {
			t.Errorf("style.css debería contener %q", want)
		}
	}
	if strings.Contains(css, ".tema-aluminio .tabs,.tema-aluminio .sidebar-card{background:var(--alu-barra)") {
		t.Error("tabs y rails de aluminio no deberían llevar el metal de fondo")
	}
	glossStart := strings.Index(css, ".tema-aluminio.nav-link:after")
	if glossStart < 0 {
		t.Fatal("no se encontró el gloss de aluminio")
	}
	gloss := css[glossStart:]
	if end := strings.Index(gloss, "}"); end >= 0 {
		gloss = gloss[:end]
	}
	if !strings.Contains(gloss, "border-radius:999px999px45%45%") {
		t.Error("el gloss de aluminio debería conservar la burbuja redondeada")
	}
	for _, selector := range []string{".tema-aluminio body", ".tema-aluminio .site-header,.tema-aluminio footer"} {
		if strings.Contains(cssBlock(css, selector), "background-attachment:fixed") {
			t.Errorf("%s no debería usar background-attachment fixed", selector)
		}
	}
}

// TestAquaAluminioDarkParity cuida que el oscuro de aqua y aluminio conserve
// el acabado del claro: paneles planos, los mismos botones de gel, gloss
// compartido y chrome propio, en vez de una piel distinta.
func TestAquaAluminioDarkParity(t *testing.T) {
	s, _ := newTestServer(t)
	c, ts := newClient(t, s)
	css := strings.ReplaceAll(getBody(t, c, ts+"/static/css/style.css"), " ", "")

	aquaDark := cssBlock(css, ".tema-aqua.dark")
	for _, want := range []string{
		"--color-bloque:#1f1f1f",
		"--color-bloque-hover:#2a2a2a",
		"--color-white:#181818",
		"--aqua-panel:#1f1f1f",
		"--aqua-campo:#141414",
		"--aqua-boton:linear-gradient(180deg,#22272b",
		"--aqua-borde-boton:#8a8a8a",
		"--aqua-texto-boton:#e6f3fb",
		"--aqua-gloss:.3",
		"--aqua-barra:repeating-linear-gradient(0deg,#ffffff0d01px,transparent1px3px),linear-gradient(180deg,#2a2a2a0%,#20202045%",
	} {
		if !strings.Contains(aquaDark, want) {
			t.Errorf("el bloque oscuro de aqua debería contener %q", want)
		}
	}
	// El botón seleccionado sigue siendo el azul del claro.
	for _, old := range []string{
		"--aqua-activo:", "--aqua-activo-hover:", "--aqua-brillo-boton:",
		"--aqua-brillo-boton-hover:", "--aqua-brillo-boton-activo:",
	} {
		if strings.Contains(aquaDark, old) {
			t.Errorf("el bloque oscuro de aqua no debería redefinir %q", old)
		}
	}
	if !strings.Contains(cssBlock(css, ".tema-aqua"), "--aqua-activo:linear-gradient(180deg,#0342b9") {
		t.Error("el botón seleccionado de aqua debería conservar el azul del claro")
	}

	aluDark := cssBlock(css, ".tema-aluminio.dark")
	for _, want := range []string{
		"--alu-panel:#1a2026",
		"--alu-boton:linear-gradient(180deg,#22272b",
		"--alu-borde-boton:#8a8a8a",
		"--alu-texto-boton:#e6e7e9",
		"--alu-gloss:.3",
	} {
		if !strings.Contains(aluDark, want) {
			t.Errorf("el bloque oscuro de aluminio debería contener %q", want)
		}
	}
	for _, old := range []string{
		"--alu-activo:", "--alu-activo-hover:", "--alu-activo-texto:",
		"--alu-brillo-boton:", "--alu-brillo-boton-hover:", "--alu-brillo-boton-activo:",
	} {
		if strings.Contains(aluDark, old) {
			t.Errorf("el bloque oscuro de aluminio no debería redefinir %q", old)
		}
	}
	if !strings.Contains(cssBlock(css, ".tema-aluminio"), "--alu-activo-texto:#000") {
		t.Error("el gel azul de aluminio debería usar texto negro en ambos modos")
	}

	// El gloss dejó de estar limitado al modo claro.
	for _, want := range []string{
		".tema-aqua.nav-link:after",
		".tema-aqua.btn:after",
		".tema-aluminio.nav-link:after",
		".tema-aluminio.btn:after",
	} {
		if !strings.Contains(css, want) {
			t.Errorf("style.css debería contener el gloss %q", want)
		}
	}
	for _, old := range []string{
		".tema-aqua:not(.dark).nav-link:after",
		".tema-aluminio:not(.dark).nav-link:after",
		".tema-aqua:not(.dark).btn-primary",
		".tema-aluminio:not(.dark).btn-primary",
	} {
		if strings.Contains(css, old) {
			t.Errorf("style.css ya no debería limitar %q al claro", old)
		}
	}
	// El texto negro de los controles azules también aplica en oscuro.
	for _, want := range []string{".tema-aqua.btn-primary", ".tema-aluminio.btn-primary"} {
		if !strings.Contains(css, want) {
			t.Errorf("style.css debería aplicar el texto negro de %q en ambos modos", want)
		}
	}
	if !strings.Contains(css, "background:var(--aqua-activo);color:#000;text-shadow:none") {
		t.Error("el gel azul de aqua debería usar texto negro en ambos modos")
	}

	// El escritorio oscuro de aqua es liso, como el claro.
	if strings.Contains(cssBlock(css, ".tema-aqua.dark body"), "repeating-linear-gradient") {
		t.Error("el fondo oscuro de aqua no debería llevar pinstripes globales")
	}
	// El pie oscuro vuelve a compartir la barra rayada del chrome.
	if footer := cssBlock(css, ".tema-aqua.dark footer"); !strings.Contains(footer, "background:var(--aqua-barra)") {
		t.Error("el pie oscuro de aqua debería usar la barra del chrome")
	}
}

// TestAeroChrome cuida la taskbar oscura del pie y el gloss de vidrio que
// acercan aero a las referencias de Vista/7.
func TestAeroChrome(t *testing.T) {
	s, _ := newTestServer(t)
	c, ts := newClient(t, s)
	css := strings.ReplaceAll(getBody(t, c, ts+"/static/css/style.css"), " ", "")

	if !strings.Contains(cssBlock(css, ".tema-aero"), "--vista-gloss:.4") {
		t.Error("el modo claro de aero debería definir el gloss de vidrio")
	}
	if !strings.Contains(cssBlock(css, ".tema-aero.dark"), "--vista-gloss:.25") {
		t.Error("el modo oscuro de aero debería definir su gloss de vidrio")
	}
	if footer := cssBlock(css, ".tema-aero footer"); !strings.Contains(footer, "background:var(--vista-barra-lateral)") {
		t.Error("el pie de aero debería usar el vidrio oscuro del header")
	}
	for _, want := range []string{
		".tema-aero footer nav[aria-label=principal] a",
		".tema-aero .btn:after",
		".tema-aero .tab:after",
		"mix-blend-mode:color-dodge",
	} {
		if !strings.Contains(css, strings.ReplaceAll(want, " ", "")) {
			t.Errorf("style.css debería contener %q", want)
		}
	}
}

// TestSkinThemesDarkMode cuida la paridad del modo oscuro: cada piel redefine
// en su bloque .dark las variables que visten el chrome y los campos, para que
// no queden superficies claras sobre fondo oscuro.
func TestSkinThemesDarkMode(t *testing.T) {
	s, _ := newTestServer(t)
	c, ts := newClient(t, s)
	css := strings.ReplaceAll(getBody(t, c, ts+"/static/css/style.css"), " ", "")

	checks := map[string][]string{
		".tema-frutiger.dark": {
			"--frutiger-campo:", "--frutiger-panel:", "--frutiger-borde:",
		},
		".tema-aqua.dark": {
			"--aqua-panel:", "--aqua-barra:", "--aqua-titulo:", "--aqua-titulo-borde:",
			"--aqua-campo:",
		},
		".tema-aluminio.dark": {
			"--alu-panel:", "--alu-barra:", "--alu-titulo-texto:", "--alu-titulo-borde:",
			"--alu-campo:",
		},
		".tema-luna.dark": {
			"--luna-campo:", "--luna-titulo-borde:",
			"--luna-boton-activo:", "--luna-brillo-activo:",
		},
		".tema-aero.dark": {
			"--vista-campo:", "--vista-titulo-borde:", "--vista-activo-hover:",
			"--vista-boton-activo:", "--vista-brillo-activo:", "--vista-gloss:",
		},
		".tema-noventa.dark": {
			"--noventa-campo:",
		},
	}
	for selector, vars := range checks {
		block := cssBlock(css, selector)
		if block == "" {
			t.Fatalf("no se encontró el bloque %s en style.css", selector)
		}
		for _, v := range vars {
			if !strings.Contains(block, v) {
				t.Errorf("%s debería definir %s", selector, v)
			}
		}
	}
}

// cssBlock concatena las declaraciones de todos los bloques selector{...} del
// CSS minificado: un tema puede repartir sus variables en más de un bloque.
// El selector se normaliza sin espacios porque los tests leen style.css así.
func cssBlock(css, selector string) string {
	selector = strings.ReplaceAll(selector, " ", "")
	var out strings.Builder
	rest := css
	for {
		start := strings.Index(rest, selector+"{")
		if start < 0 {
			return out.String()
		}
		body := rest[start+len(selector)+1:]
		end := strings.Index(body, "}")
		if end < 0 {
			return out.String()
		}
		out.WriteString(body[:end])
		rest = body[end+1:]
	}
}

// TestSettingsRemovedPaletteFallsBack documenta la retirada del catálogo viejo:
// una cookie o un POST con un id retirado cae al default sin migración.
func TestSettingsRemovedPaletteFallsBack(t *testing.T) {
	s, _ := newTestServer(t)
	c, ts := newClient(t, s)
	for _, viejo := range []string{"cafe", "tomorrow", "photon", "terminal", "pergamino", "vino"} {
		res, err := c.PostForm(ts+"/settings", withCSRF(t, c, ts, map[string][]string{"tema": {viejo}}))
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if got := cookieValue(res, "cdc_tema"); got != "azul" {
			t.Fatalf("el tema retirado %s debería caer a azul, es %q", viejo, got)
		}
	}
}

func TestSettingsOnlyPaletteWithoutMode(t *testing.T) {
	s, _ := newTestServer(t)
	c, ts := newClient(t, s)
	res, err := c.PostForm(ts+"/settings", withCSRF(t, c, ts, map[string][]string{
		"tema": {"aero"},
	}))
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	cookies := map[string]string{}
	for _, ck := range res.Cookies() {
		cookies[ck.Name] = ck.Value
	}
	if cookies["cdc_tema"] != "aero" {
		t.Fatalf("la cookie de tema debería ser aero, es %q", cookies["cdc_tema"])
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
		"tema":  {"luna"},
		"csrf":  {token},
	})
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusSeeOther {
		t.Fatalf("guardar logueado: status=%d", res.StatusCode)
	}
	if got := cookieValue(res, "cdc_tema"); got != "luna" {
		t.Fatalf("la cookie de tema debería ser luna, es %q", got)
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
		"tema":  {"noventa"},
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
