package server_test

import (
	"fmt"
	"io"
	stdhttp "net/http"
	"net/url"
	"strings"
	"testing"

	"cdc/internal/models"
)

// sendMessage manda un mensaje y devuelve el status.
func sendMessage(t *testing.T, c *stdhttp.Client, ts, token, to, body string) int {
	t.Helper()
	res, err := c.PostForm(ts+"/mensajes/"+to, url.Values{"body": {body}, "csrf": {token}})
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	return res.StatusCode
}

func TestMessagesSendAndConversation(t *testing.T) {
	s, gdb := newTestServer(t)
	cA, ts, tokA, _ := loginUser(t, s, gdb, "ana")
	cB, _, _, _ := loginUser(t, s, gdb, "beto")

	if st := sendMessage(t, cA, ts, tokA, "beto", "hola beto"); st != stdhttp.StatusSeeOther {
		t.Fatalf("enviar: status=%d", st)
	}

	// Beto ve el mensaje como no leído en su bandeja y en el badge.
	home := getBody(t, cB, ts+"/")
	if !strings.Contains(home, "mensajes <b>1</b>") {
		t.Fatalf("el header de beto debería mostrar 1 mensaje sin leer; body: %.300s", home)
	}
	inbox := getBody(t, cB, ts+"/mensajes")
	if !strings.Contains(inbox, "@ana") || !strings.Contains(inbox, "1 sin leer") || !strings.Contains(inbox, "hola beto") {
		t.Fatalf("la bandeja debería listar la conversación; body: %.400s", inbox)
	}

	// Abrir la conversación la marca leída.
	conv := getBody(t, cB, ts+"/mensajes/ana")
	if !strings.Contains(conv, "hola beto") || !strings.Contains(conv, `action="/mensajes/ana"`) {
		t.Fatalf("la conversación debería mostrar el mensaje y el composer; body: %.400s", conv)
	}
	after := getBody(t, cB, ts+"/")
	if strings.Contains(after, "mensajes <b>") {
		t.Fatal("al abrir la conversación los mensajes deberían quedar leídos")
	}
}

// La bandeja debe listar al interlocutor de la conversación aunque el último
// mensaje lo haya mandado el propio usuario.
func TestMessagesInboxUsesPeerWhenLastMessageIsMine(t *testing.T) {
	s, gdb := newTestServer(t)
	cA, ts, tokA, _ := loginUser(t, s, gdb, "ana")
	cB, tsB, tokB, _ := loginUser(t, s, gdb, "beto")

	if st := sendMessage(t, cA, ts, tokA, "beto", "hola beto"); st != stdhttp.StatusSeeOther {
		t.Fatalf("ana: status=%d", st)
	}
	if st := sendMessage(t, cB, tsB, tokB, "ana", "hola ana"); st != stdhttp.StatusSeeOther {
		t.Fatalf("beto: status=%d", st)
	}

	inbox := getBody(t, cB, tsB+"/mensajes")
	if !strings.Contains(inbox, `href="/mensajes/ana"`) {
		t.Fatalf("la bandeja de beto debería enlazar a /mensajes/ana; body: %.400s", inbox)
	}
	if strings.Contains(inbox, `href="/mensajes/beto"`) {
		t.Fatalf("la bandeja no debería enlazar al propio usuario; body: %.400s", inbox)
	}
}

func TestConversationShowsBothSides(t *testing.T) {
	s, gdb := newTestServer(t)
	cA, ts, tokA, _ := loginUser(t, s, gdb, "ana")
	_, _, tokB, _ := loginUser(t, s, gdb, "beto")
	cB, tsB := newClient(t, s)
	loginAs(t, cB, tsB, "beto", "clave12345")

	if st := sendMessage(t, cA, ts, tokA, "beto", "mensaje de ana"); st != stdhttp.StatusSeeOther {
		t.Fatalf("ana: status=%d", st)
	}
	if st := sendMessage(t, cB, tsB, tokB, "ana", "respuesta de beto"); st != stdhttp.StatusSeeOther {
		t.Fatalf("beto: status=%d", st)
	}
	conv := getBody(t, cA, ts+"/mensajes/beto")
	if !strings.Contains(conv, "mensaje de ana") || !strings.Contains(conv, "respuesta de beto") {
		t.Fatalf("la conversación debería mostrar los dos mensajes; body: %.400s", conv)
	}
	if strings.Index(conv, "mensaje de ana") > strings.Index(conv, "respuesta de beto") {
		t.Error("los mensajes deberían leerse del más viejo al más nuevo")
	}
}

// El listado va del más nuevo al más viejo: la página 1 es la más reciente y
// el link "ver mensajes anteriores" debe apuntar a la página siguiente.
func TestConversationLinksToOlderMessages(t *testing.T) {
	s, gdb := newTestServer(t)
	cA, ts, _, anaID := loginUser(t, s, gdb, "ana")
	_, _, _, betoID := loginUser(t, s, gdb, "beto")

	for i := 1; i <= 21; i++ {
		m := models.Message{
			FromID: anaID, ToID: betoID,
			Body: fmt.Sprintf("mensaje %02d", i), CreatedAt: int64(i),
		}
		if err := gdb.Create(&m).Error; err != nil {
			t.Fatal(err)
		}
	}

	page1 := getBody(t, cA, ts+"/mensajes/beto")
	if !strings.Contains(page1, `href="/mensajes/beto?pagina=2"`) ||
		!strings.Contains(page1, "ver mensajes anteriores") {
		t.Fatalf("la página 1 debería enlazar a los mensajes anteriores; body: %.500s", page1)
	}
	if !strings.Contains(page1, "mensaje 21") || strings.Contains(page1, "mensaje 01") {
		t.Fatalf("la página 1 debería traer solo los mensajes nuevos; body: %.500s", page1)
	}

	page2 := getBody(t, cA, ts+"/mensajes/beto?pagina=2")
	if !strings.Contains(page2, `href="/mensajes/beto?pagina=1"`) ||
		!strings.Contains(page2, "ver mensajes más nuevos") {
		t.Fatalf("la página 2 debería enlazar a los mensajes nuevos; body: %.500s", page2)
	}
	if !strings.Contains(page2, "mensaje 01") {
		t.Fatalf("la página 2 debería traer el mensaje más viejo; body: %.500s", page2)
	}
}

func TestMessagesReject(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts, token, _ := loginUser(t, s, gdb, "ana")
	loginUser(t, s, gdb, "beto")

	// Vacío y demasiado largo (el tope son 1.000 caracteres).
	if st := sendMessage(t, c, ts, token, "beto", "   "); st != stdhttp.StatusUnprocessableEntity {
		t.Fatalf("mensaje vacío: status=%d", st)
	}
	if st := sendMessage(t, c, ts, token, "beto", strings.Repeat("x", 1001)); st != stdhttp.StatusUnprocessableEntity {
		t.Fatalf("mensaje largo: status=%d", st)
	}
	// A uno mismo y a un usuario inexistente.
	if st := sendMessage(t, c, ts, token, "ana", "hola yo"); st != stdhttp.StatusBadRequest {
		t.Fatalf("auto-mensaje: status=%d", st)
	}
	var n int64
	gdb.Model(&models.Message{}).Count(&n)
	if n != 0 {
		t.Fatalf("no debería haberse guardado ningún mensaje, hay %d", n)
	}
}

func TestMessagesRequireLogin(t *testing.T) {
	s, _ := newTestServer(t)
	c, ts := newClient(t, s)
	for _, path := range []string{"/mensajes", "/mensajes/ana"} {
		res, err := c.Get(ts + path)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != stdhttp.StatusSeeOther || !strings.HasPrefix(res.Header.Get("Location"), "/login?next=") {
			t.Fatalf("%s: anónimo debería ir a /login con next (status=%d loc=%q)", path, res.StatusCode, res.Header.Get("Location"))
		}
	}
}

// La bandeja pagina las conversaciones: con 21 interlocutores hay dos páginas.
func TestMessagesInboxPaginates(t *testing.T) {
	s, gdb := newTestServer(t)
	ana, ts, _, anaID := loginUser(t, s, gdb, "ana")

	for i := 1; i <= 21; i++ {
		peer := models.User{
			Username:     fmt.Sprintf("par%02d", i),
			PasswordHash: mustHash(t, "clave12345"),
			CreatedAt:    models.Now(),
		}
		if err := gdb.Create(&peer).Error; err != nil {
			t.Fatal(err)
		}
		m := models.Message{
			FromID: peer.ID, ToID: anaID,
			Body: fmt.Sprintf("hola %02d", i), CreatedAt: int64(i),
		}
		if err := gdb.Create(&m).Error; err != nil {
			t.Fatal(err)
		}
	}

	page1 := getBody(t, ana, ts+"/mensajes")
	if !strings.Contains(page1, `href="/mensajes?pagina=2"`) {
		t.Fatalf("la bandeja debería enlazar a la página 2; body: %.400s", page1)
	}
	if !strings.Contains(page1, `href="/mensajes/par21"`) || strings.Contains(page1, `href="/mensajes/par01"`) {
		t.Fatalf("la página 1 debería traer las conversaciones nuevas; body: %.400s", page1)
	}

	page2 := getBody(t, ana, ts+"/mensajes?pagina=2")
	if !strings.Contains(page2, `href="/mensajes/par01"`) {
		t.Fatalf("la página 2 debería traer la conversación más vieja; body: %.400s", page2)
	}
}

// Un envío rechazado vuelve a la conversación con el error y el borrador.
func TestMessageErrorKeepsDraft(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts, token, _ := loginUser(t, s, gdb, "ana")
	loginUser(t, s, gdb, "beto")

	long := strings.Repeat("x", 1001)
	res, err := c.PostForm(ts+"/mensajes/beto", url.Values{"body": {long}, "csrf": {token}})
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusUnprocessableEntity {
		t.Fatalf("mensaje largo debería dar 422, status=%d", res.StatusCode)
	}
	html := string(body)
	if !strings.Contains(html, "supera los 1.000") {
		t.Errorf("el 422 debería explicar el motivo; body: %.300s", html)
	}
	if !strings.Contains(html, long) {
		t.Error("el 422 debería conservar el borrador")
	}
}

func TestMessagesRateLimit(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts, token, _ := loginUser(t, s, gdb, "ana")
	loginUser(t, s, gdb, "beto")

	// El limitador permite 20 por hora: el 21 debería dar 429.
	var last int
	for i := 0; i < 21; i++ {
		last = sendMessage(t, c, ts, token, "beto", "hola")
	}
	if last != stdhttp.StatusTooManyRequests {
		t.Fatalf("el mensaje 21 debería dar 429, dio %d", last)
	}
}
