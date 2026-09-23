package server_test

import (
	"io"
	stdhttp "net/http"
	"strconv"
	"strings"
	"testing"
)

func TestRecentCookie(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	au := seedUser(t, gdb, "autor")
	first := seedPost(t, gdb, au, "short", "", "primero visto", 2, 0)
	second := seedPost(t, gdb, au, "short", "", "segundo visto", 1, 0)

	res, err := c.Get(ts + "/posts/" + itoa(first))
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if !hasRecentCookie(res, first) {
		t.Fatal("ver un post debería setear la cookie de recientes")
	}

	res, err = c.Get(ts + "/posts/" + itoa(second))
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if !hasRecentCookie(res, second) {
		t.Fatal("la cookie debería actualizarse con el último post")
	}

	res, err = c.Get(ts + "/")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	html := string(body)
	if !strings.Contains(html, "último visitado") {
		t.Fatal("el rail debería mostrar último visitado")
	}
	if strings.Index(html, "segundo visto") > strings.Index(html, "primero visto") {
		t.Fatal("el más reciente debería ir primero")
	}
}

func TestRecentCookieCap(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	au := seedUser(t, gdb, "autor")
	ids := make([]uint, 0, 6)
	for i := 0; i < 6; i++ {
		ids = append(ids, seedPost(t, gdb, au, "short", "", "post reciente", i, 0))
	}
	var recent string
	for _, id := range ids {
		res, err := c.Get(ts + "/posts/" + itoa(id))
		if err != nil {
			t.Fatal(err)
		}
		for _, ck := range res.Cookies() {
			if ck.Name == "cdc_recent" {
				recent = ck.Value
			}
		}
		res.Body.Close()
	}
	if count := strings.Count(recent, "-") + 1; count != 5 {
		t.Fatalf("la cookie debería guardar 5 posts, guardó %d (%q)", count, recent)
	}
}

func hasRecentCookie(res *stdhttp.Response, id uint) bool {
	for _, ck := range res.Cookies() {
		if ck.Name != "cdc_recent" {
			continue
		}
		for _, part := range strings.Split(ck.Value, "-") {
			if n, err := strconv.ParseUint(part, 10, 64); err == nil && uint(n) == id {
				return true
			}
		}
	}
	return false
}
