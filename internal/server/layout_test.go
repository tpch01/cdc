package server_test

import (
	"io"
	stdhttp "net/http"
	"strings"
	"testing"

	"cdc/internal/models"
)

// getBody hace el GET y devuelve el HTML (falla si no es 200).
func getBody(t *testing.T, c *stdhttp.Client, url string) string {
	t.Helper()
	res, err := c.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusOK {
		t.Fatalf("GET %s: status=%d", url, res.StatusCode)
	}
	return string(body)
}

// El layout lo elige cada página (docs/design.md): tablón = rail tuyo + main +
// rail del sitio, documento = columna centrada sin rails, auth = sin rails con
// aside propio. Si una página cambia de layout sin querer, este test lo marca.
func TestPageLayouts(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	au := seedUser(t, gdb, "autor")
	com := models.Community{Slug: "juegos", Name: "Juegos", CreatedAt: models.Now()}
	if err := gdb.Create(&com).Error; err != nil {
		t.Fatal(err)
	}
	id := seedPost(t, gdb, au, "long", "título del post", "contenido", 1, 0)
	gdb.Model(&models.Post{}).Where("id = ?", id).Update("community_id", com.ID)

	cases := []struct {
		url    string
		asides int
	}{
		// tablón: rail izquierdo (base) + rail del sitio (página)
		{"/", 2},
		{"/c/juegos", 2},
		{"/posts/" + itoa(id), 2},
		{"/comunidades", 2},
		{"/comunidades?tab=actividad", 2},
		{"/popular", 2},
		{"/u/autor", 2},
		{"/buscar?q=título", 2},
		{"/settings", 2},
		{"/settings?tab=lectura", 2},
		// documento: sin rails, columna centrada
		{"/bienvenida", 0},
		{"/faq", 0},
		{"/reglas", 0},
		{"/soporte", 0},
		{"/acerca", 0},
		{"/legal", 0},
		{"/noticias", 0},
		{"/blog", 0},
		// auth: sin rails; login y registro traen su propio aside
		{"/login", 1},
		{"/register", 1},
	}
	for _, tc := range cases {
		html := getBody(t, c, ts+tc.url)
		if got := strings.Count(html, "<aside"); got != tc.asides {
			t.Errorf("%s debería tener %d asides, tiene %d", tc.url, tc.asides, got)
		}
		if tc.asides == 0 && !strings.Contains(html, `<div class="mx-auto max-w-3xl space-y-3">`) {
			t.Errorf("%s (documento) debería usar la columna centrada", tc.url)
		}
	}

	// Avisos, bandeja y conversación piden sesión: layout tablón y rail del
	// sitio cargado (stats, top usuarios, comunidades), no vacío.
	priv, tsPriv, _, _ := loginUser(t, s, gdb, "lector")
	loginUser(t, s, gdb, "par")
	for _, url := range []string{"/notificaciones", "/mensajes", "/mensajes/par"} {
		html := getBody(t, priv, tsPriv+url)
		if got := strings.Count(html, "<aside"); got != 2 {
			t.Errorf("%s debería tener 2 asides, tiene %d", url, got)
		}
		if !strings.Contains(html, "top usuarios") {
			t.Errorf("%s debería traer el rail del sitio cargado", url)
		}
	}

	if html := getBody(t, c, ts+"/login"); !strings.Contains(html, "qué podés hacer") {
		t.Error("/login debería traer el aside de auth")
	}

	res, err := c.Get(ts + "/ruta/que/no/existe")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusNotFound {
		t.Fatalf("404: status=%d", res.StatusCode)
	}
	if strings.Contains(string(body), "<aside") {
		t.Error("la 404 es layout auth: no debería tener asides")
	}
}

// El header ya no repite el acceso a la cuenta (eso vive en el rail del
// usuario): con sesión muestra ajustes y los avisos; sin sesión, solo ajustes.
func TestHeaderSessionLinks(t *testing.T) {
	s, gdb := newTestServer(t)
	_, _, _, autor := loginUser(t, s, gdb, "autor")

	anon, tsAnon := newClient(t, s)
	anonHTML := getBody(t, anon, tsAnon+"/")
	headerAnon := anonHTML[:strings.Index(anonHTML, "</header>")]
	for _, bad := range []string{"ingresar", "registrarse", "salir", "notificaciones", "mensajes"} {
		if strings.Contains(headerAnon, bad) {
			t.Errorf("el header anónimo no debería mostrar %q", bad)
		}
	}
	if !strings.Contains(headerAnon, "ajustes") {
		t.Error("el header anónimo debería mostrar ajustes")
	}
	if !strings.Contains(anonHTML, "únete a cdc") {
		t.Error("el anónimo debería tener la invitación del rail")
	}
	// Las páginas documento también ofrecen el acceso para anónimos.
	if doc := getBody(t, anon, tsAnon+"/faq"); !strings.Contains(doc, "únete a cdc") {
		t.Error("las páginas de info deberían ofrecer la invitación para anónimos")
	}

	c, ts := newClient(t, s)
	loginAs(t, c, ts, "autor", "clave12345")
	html := getBody(t, c, ts+"/")
	header := html[:strings.Index(html, "</header>")]
	if !strings.Contains(header, "notificaciones") || !strings.Contains(header, "mensajes") {
		t.Error("el header con sesión debería mostrar avisos y mensajes")
	}
	if strings.Contains(header, "@autor") || strings.Contains(header, "salir") {
		t.Error("el header no debería repetir el usuario ni el logout")
	}
	if !strings.Contains(html, "mi perfil") || !strings.Contains(html, `action="/logout"`) {
		t.Error("el rail debería tener mi perfil y salir")
	}
	_ = autor
}
