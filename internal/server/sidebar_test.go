package server_test

import (
	"io"
	"strings"
	"testing"

	"cdc/internal/models"
)

func TestSidebarShowsFollowing(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	gdb.Create(&models.User{Username: "yo", PasswordHash: mustHash(t, "clave12345"), CreatedAt: models.Now()})
	gdb.Create(&models.User{Username: "seguidito", PasswordHash: "x", CreatedAt: models.Now()})
	loginAs(t, c, ts, "yo", "clave12345")

	var yo, seg models.User
	gdb.Where("username = ?", "yo").First(&yo)
	gdb.Where("username = ?", "seguidito").First(&seg)
	gdb.Create(&models.Follow{FollowerID: yo.ID, FolloweeID: seg.ID, CreatedAt: models.Now()})

	res, _ := c.Get(ts + "/")
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if !strings.Contains(string(body), "siguiendo") || !strings.Contains(string(body), "@seguidito") {
		t.Fatal("el sidebar debería mostrar al usuario seguido")
	}
}

func TestSidebarRoles(t *testing.T) {
	s, gdb := newTestServer(t)

	c, ts := newClient(t, s)
	res, err := c.Get(ts + "/")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if !strings.Contains(string(body), "únete a cdc") {
		t.Fatal("el rail anónimo debería invitar a unirse")
	}

	gdb.Create(&models.User{Username: "yo", PasswordHash: mustHash(t, "clave12345"), CreatedAt: models.Now()})
	c2, ts2 := newClient(t, s)
	loginAs(t, c2, ts2, "yo", "clave12345")
	res, err = c2.Get(ts2 + "/")
	if err != nil {
		t.Fatal(err)
	}
	body, _ = io.ReadAll(res.Body)
	res.Body.Close()
	html := string(body)
	if !strings.Contains(html, "mi perfil") || !strings.Contains(html, "siguiendo") {
		t.Fatal("el rail logueado debería mostrar el perfil y siguiendo")
	}
	if strings.Contains(html, "únete a cdc") {
		t.Fatal("logueado no debería ver la tarjeta de unirse")
	}
}
