package server_test

import (
	"compress/gzip"
	"io"
	stdhttp "net/http"
	"strconv"
	"strings"
	"testing"

	"gorm.io/gorm"

	"cdc/internal/db"
	"cdc/internal/dbtest"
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

// explainPlan ejecuta EXPLAIN QUERY PLAN y devuelve las columnas "detail".
func explainPlan(gdb *gorm.DB, query string, args ...any) []string {
	rows, err := gdb.Raw("EXPLAIN QUERY PLAN "+query, args...).Rows()
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var a, b, c int
		var detail string
		if err := rows.Scan(&a, &b, &c, &detail); err == nil {
			out = append(out, detail)
		}
	}
	return out
}

func TestFeedUsesIndexes(t *testing.T) {
	gdb := dbtest.OpenTest(t)

	plan := explainPlan(gdb, `SELECT * FROM posts ORDER BY created_at DESC, id DESC LIMIT 21 OFFSET 0`)
	if !strings.Contains(strings.Join(plan, " "), "idx_posts_created") {
		t.Fatalf("recientes debería usar idx_posts_created: %v", plan)
	}

	plan = explainPlan(gdb, `SELECT * FROM posts ORDER BY points DESC, id DESC LIMIT 21 OFFSET 0`)
	if !strings.Contains(strings.Join(plan, " "), "idx_posts_popular") {
		t.Fatalf("destacados debería usar idx_posts_popular: %v", plan)
	}

	plan = explainPlan(gdb, `SELECT * FROM posts ORDER BY last_comment_at DESC, id DESC LIMIT 21 OFFSET 0`)
	if !strings.Contains(strings.Join(plan, " "), "idx_posts_bump") {
		t.Fatalf("activos debería usar idx_posts_bump: %v", plan)
	}

	plan = explainPlan(gdb, `SELECT * FROM posts WHERE community_id = 1
		ORDER BY last_comment_at DESC, id DESC LIMIT 21 OFFSET 0`)
	if !strings.Contains(strings.Join(plan, " "), "idx_posts_comm_bump") {
		t.Fatalf("boards debería usar idx_posts_comm_bump: %v", plan)
	}

	plan = explainPlan(gdb, `SELECT posts.* FROM posts
		JOIN follows ON follows.followee_id = posts.author_id AND follows.follower_id = ?
		ORDER BY posts.created_at DESC, posts.id DESC LIMIT 21 OFFSET 0`, 1)
	joined := strings.Join(plan, " ")
	if strings.Contains(joined, "SCAN") || !strings.Contains(joined, "USING INDEX") {
		t.Fatalf("siguiendo no debería hacer SCAN de tablas: %v", plan)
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
