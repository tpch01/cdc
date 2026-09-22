package server_test

import (
	"compress/gzip"
	"io"
	stdhttp "net/http"
	"strconv"
	"strings"
	"testing"

	"cdc/internal/auth"
	"cdc/internal/db"
	"cdc/internal/models"
	app "cdc/internal/server"
)

func TestGzipResponses(t *testing.T) {
	s, _ := newTestServer(t)
	c, ts := newClient(t, s)
	req, _ := stdhttp.NewRequest("GET", ts+"/", nil)
	req.Header.Set("Accept-Encoding", "gzip")
	res, err := c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.Header.Get("Content-Encoding") != "gzip" {
		t.Fatalf("se esperaba Content-Encoding: gzip, got %q", res.Header.Get("Content-Encoding"))
	}
	if v := res.Header.Get("Vary"); !strings.Contains(v, "Accept-Encoding") {
		t.Errorf("Vary debería incluir Accept-Encoding, got %q", v)
	}
	zr, err := gzip.NewReader(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(zr)
	if !strings.Contains(string(body), "<html") {
		t.Fatal("el body descomprimido debería ser HTML")
	}
}

func BenchmarkFeedPage(b *testing.B) {
	gdb, err := db.Open(":memory:")
	if err != nil {
		b.Fatal(err)
	}
	b.Cleanup(func() { _ = db.Close(gdb) })
	if err := db.Seed(gdb); err != nil {
		b.Fatal(err)
	}
	s := app.NewServer(gdb, testSecret, app.Options{})
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req, _ := stdhttp.NewRequest("GET", "/", nil)
		w := &nopWriter{h: stdhttp.Header{}}
		s.ServeHTTP(w, req)
	}
}

type nopWriter struct {
	h stdhttp.Header
}

func (n *nopWriter) Header() stdhttp.Header      { return n.h }
func (n *nopWriter) Write(p []byte) (int, error) { return len(p), nil }
func (n *nopWriter) WriteHeader(int)             {}

func BenchmarkPostDetail(b *testing.B) {
	gdb, err := db.Open(":memory:")
	if err != nil {
		b.Fatal(err)
	}
	b.Cleanup(func() { _ = db.Close(gdb) })
	if err := db.Seed(gdb); err != nil {
		b.Fatal(err)
	}
	var post models.Post
	if err := gdb.Where("kind = ?", "long").First(&post).Error; err != nil {
		b.Fatal(err)
	}
	s := app.NewServer(gdb, testSecret, app.Options{})
	path := "/posts/" + strconv.FormatUint(uint64(post.ID), 10)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req, _ := stdhttp.NewRequest("GET", path, nil)
		w := &nopWriter{h: stdhttp.Header{}}
		s.ServeHTTP(w, req)
	}
}

// BenchmarkProfilePage mide el perfil logueado (rail de usuario, stats y
// overview): el caso con más consultas por render.
func BenchmarkProfilePage(b *testing.B) {
	gdb, err := db.Open(":memory:")
	if err != nil {
		b.Fatal(err)
	}
	b.Cleanup(func() { _ = db.Close(gdb) })
	if err := db.Seed(gdb); err != nil {
		b.Fatal(err)
	}
	var u models.User
	if err := gdb.Where("username = ?", "admin").First(&u).Error; err != nil {
		b.Fatal(err)
	}
	token, err := auth.SignSession(testSecret, u.ID, u.SessionVersion, auth.SessionTTL)
	if err != nil {
		b.Fatal(err)
	}
	s := app.NewServer(gdb, testSecret, app.Options{})
	path := "/u/" + u.Username
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req, _ := stdhttp.NewRequest("GET", path, nil)
		req.AddCookie(&stdhttp.Cookie{Name: auth.CookieName, Value: token})
		w := &nopWriter{h: stdhttp.Header{}}
		s.ServeHTTP(w, req)
	}
}
