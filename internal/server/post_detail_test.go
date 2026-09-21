package server_test

import (
	"io"
	"strings"
	"testing"

	"cdc/internal/models"
)

func TestPostDetailReplyPreloadsQuote(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	au := seedUser(t, gdb, "autor")
	id := seedPost(t, gdb, au, "short", "", "post con respuesta", 1, 0)
	gdb.Create(&models.User{Username: "replier", PasswordHash: mustHash(t, "clave12345"), CreatedAt: models.Now()})
	token := loginAs(t, c, ts, "replier", "clave12345")
	cm := commentOn(t, c, ts, token, id, 0, "comentario a citar")

	res, _ := c.Get(ts + "/posts/" + itoa(id) + "?reply=" + itoa(cm))
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	html := string(body)
	if !strings.Contains(html, `name="parent_id" value="`+itoa(cm)+`"`) {
		t.Fatal("debería precargar el parent_id del comentario citado")
	}
	if !strings.Contains(html, "respondiendo al comentario No."+itoa(cm)) {
		t.Fatal("debería indicar que está respondiendo al comentario")
	}
	if !strings.Contains(html, "&gt;&gt;"+itoa(cm)) {
		t.Fatal("la cita >>N debería precargarse en el textarea")
	}
}
