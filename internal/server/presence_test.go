package server_test

import (
	"io"
	"strings"
	"testing"

	"cdc/internal/models"
)

func TestPresenceUpdatesLastSeen(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	gdb.Create(&models.User{Username: "presente", PasswordHash: mustHash(t, "clave12345"), CreatedAt: models.Now()})
	loginAs(t, c, ts, "presente", "clave12345")

	var u models.User
	if err := gdb.Where("username = ?", "presente").First(&u).Error; err != nil {
		t.Fatal(err)
	}
	if u.LastSeen == 0 {
		t.Fatal("last_seen debería actualizarse con la sesión activa")
	}

	res, _ := c.Get(ts + "/")
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if !strings.Contains(string(body), "online") {
		t.Fatal("el sidebar debería mostrar estadísticas con online")
	}
}
