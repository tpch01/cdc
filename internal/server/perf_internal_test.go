package server

import (
	"strings"
	"testing"

	"gorm.io/gorm"

	"cdc/internal/dbtest"
	"cdc/internal/models"
)

// explainPlan devuelve el plan de SQLite como texto.
func explainPlan(t *testing.T, gdb *gorm.DB, query string, args ...any) string {
	t.Helper()
	rows, err := gdb.Raw("EXPLAIN QUERY PLAN "+query, args...).Rows()
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var details []string
	for rows.Next() {
		var a, b, c int
		var detail string
		if err := rows.Scan(&a, &b, &c, &detail); err != nil {
			t.Fatal(err)
		}
		details = append(details, detail)
	}
	return strings.Join(details, " ")
}

// drySQL arma el SQL real (con las vars interpoladas) que GORM ejecutaría
// para el query del feed, sin tocar la base.
func drySQL(t *testing.T, gdb *gorm.DB, build func(s *Server) *gorm.DB) string {
	t.Helper()
	s := &Server{db: gdb.Session(&gorm.Session{DryRun: true})}
	stmt := build(s).Find(&[]models.Post{}).Statement
	return gdb.Dialector.Explain(stmt.SQL.String(), stmt.Vars...)
}

func TestFeedBaseUsesIndexes(t *testing.T) {
	gdb := dbtest.OpenTest(t)

	cases := []struct {
		name      string
		build     func(s *Server) *gorm.DB
		wantIndex string
	}{
		{"recientes", func(s *Server) *gorm.DB { return s.feedBase("recientes", 0) }, "idx_posts_created"},
		{"destacados", func(s *Server) *gorm.DB { return s.feedBase("destacados", 0) }, "idx_posts_popular"},
		{"activos", func(s *Server) *gorm.DB { return s.feedBase("activos", 0) }, "idx_posts_bump"},
		{"board", func(s *Server) *gorm.DB { return s.communityBase(1, 0) }, "idx_posts_comm_bump"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			sql := drySQL(t, gdb, tc.build)
			if plan := explainPlan(t, gdb, sql); !strings.Contains(plan, tc.wantIndex) {
				t.Fatalf("%s debería usar %s; plan: %s\nsql: %s", tc.name, tc.wantIndex, plan, sql)
			}
		})
	}
}

func TestFeedSiguiendoJoinsIndexes(t *testing.T) {
	gdb := dbtest.OpenTest(t)

	sql := drySQL(t, gdb, func(s *Server) *gorm.DB { return s.feedBase("siguiendo", 7) })
	plan := explainPlan(t, gdb, sql)
	if strings.Contains(plan, "SCAN posts") || !strings.Contains(plan, "USING INDEX") {
		t.Fatalf("siguiendo no debería escanear posts: %s\nsql: %s", plan, sql)
	}
}

// Las tabs de /popular deben resolver el orden con los índices de posts:
// recientes por fecha y "más puntos" por el denormalizado (ADR-21).
func TestPopularUsesIndexes(t *testing.T) {
	gdb := dbtest.OpenTest(t)

	cases := []struct {
		name      string
		build     func(s *Server) *gorm.DB
		wantIndex string
	}{
		{"recientes", func(s *Server) *gorm.DB { return s.popularTabQuery("recientes", 0) }, "idx_posts_created"},
		{"puntos", func(s *Server) *gorm.DB { return s.popularTabQuery("puntos", 0) }, "idx_posts_popular"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			sql := drySQL(t, gdb, tc.build)
			if plan := explainPlan(t, gdb, sql); !strings.Contains(plan, tc.wantIndex) {
				t.Fatalf("%s debería usar %s; plan: %s\nsql: %s", tc.name, tc.wantIndex, plan, sql)
			}
		})
	}
}

// La pestaña "recomendadas" de /comunidades debe resolver el último bump por
// comunidad con el índice de comunidades, sin escanear posts por cada una.
func TestCommunitiesByActivityUsesIndex(t *testing.T) {
	gdb := dbtest.OpenTest(t)

	sql := drySQL(t, gdb, func(s *Server) *gorm.DB { return s.communitiesByActivityQuery() })
	if plan := explainPlan(t, gdb, sql); !strings.Contains(plan, "idx_posts_comm_bump") {
		t.Fatalf("recomendadas debería usar idx_posts_comm_bump; plan: %s\nsql: %s", plan, sql)
	}
}

// Las pestañas "votados ±" filtran por user_id y ordenan por created_at: el
// índice compuesto resuelve el join como covering index (el orden por una
// columna de otra tabla deja un sort del lado posts, inevitable).
func TestProfileVotesUsesIndex(t *testing.T) {
	gdb := dbtest.OpenTest(t)

	sql := drySQL(t, gdb, func(s *Server) *gorm.DB {
		return notBlockedPosts(s.db.Model(&models.Post{}).Joins(
			"JOIN votes ON votes.post_id = posts.id AND votes.user_id = ? AND votes.value = ?", 7, 1), 7).
			Select("posts.*").
			Order("votes.created_at DESC, posts.id DESC")
	})
	plan := explainPlan(t, gdb, sql)
	if !strings.Contains(plan, "USING COVERING INDEX idx_votes_user_created") {
		t.Fatalf("votados debería resolver el join con el índice compuesto; plan: %s\nsql: %s", plan, sql)
	}
	if strings.Contains(plan, "SCAN votes") {
		t.Fatalf("votados no debería escanear votes; plan: %s\nsql: %s", plan, sql)
	}
}

// Los comentarios de perfil (y su conteo) deben resolverse por autor sin
// escanear la tabla ni ordenar en memoria.
func TestProfileCommentsUsesIndex(t *testing.T) {
	gdb := dbtest.OpenTest(t)

	sql := drySQL(t, gdb, func(s *Server) *gorm.DB { return s.profileCommentsBase(7, 0) })
	plan := explainPlan(t, gdb, sql)
	if !strings.Contains(plan, "idx_comments_author") {
		t.Fatalf("los comentarios de perfil deberían usar idx_comments_author; plan: %s\nsql: %s", plan, sql)
	}
	if strings.Contains(plan, "TEMP B-TREE") {
		t.Fatalf("el índice debería cubrir el orden sin sort en memoria; plan: %s\nsql: %s", plan, sql)
	}
}
