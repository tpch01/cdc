package server_test

import (
	"io"
	stdhttp "net/http"
	"strings"
	"testing"

	"cdc/internal/models"
)

func TestCommunityPage(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	au := seedUser(t, gdb, "autor")
	com := models.Community{Slug: "juegos", Name: "Juegos", Description: "Todo sobre juegos.", CreatedAt: models.Now()}
	if err := gdb.Create(&com).Error; err != nil {
		t.Fatal(err)
	}
	seedPost(t, gdb, au, "long", "En comunidad", "post de comunidad", 1, 0)
	var p models.Post
	gdb.Where("title = ?", "En comunidad").First(&p)
	gdb.Model(&p).Update("community_id", com.ID)
	seedPost(t, gdb, au, "short", "", "no entra a la comunidad", 1, 0)

	res, _ := c.Get(ts + "/c/juegos")
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusOK {
		t.Fatalf("comunidad: status=%d", res.StatusCode)
	}
	if !strings.Contains(string(body), "#Juegos") || !strings.Contains(string(body), "En comunidad") {
		t.Fatal("la comunidad debería mostrar su nombre y sus posts")
	}
	if strings.Contains(string(body), "no entra a la comunidad") {
		t.Fatal("solo posts largos entran a la comunidad")
	}
}

func TestCommunityUnknown(t *testing.T) {
	s, _ := newTestServer(t)
	c, ts := newClient(t, s)
	res, _ := c.Get(ts + "/c/noexiste")
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusNotFound {
		t.Fatalf("comunidad inexistente debería dar 404, status=%d", res.StatusCode)
	}
}
