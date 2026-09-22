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

// Los rankings por período de /tops deben resolver la ventana con los índices
// nuevos y el "todo" con el de puntos denormalizado (ADR-17).
func TestTopsUsesIndexes(t *testing.T) {
	gdb := dbtest.OpenTest(t)

	cases := []struct {
		name      string
		build     func(s *Server) *gorm.DB
		wantIndex string
	}{
		{"posts todo", func(s *Server) *gorm.DB { return s.topsPostsQuery("todo", 0, 0) }, "idx_posts_popular"},
		{"posts semana", func(s *Server) *gorm.DB { return s.topsPostsQuery("semana", 1, 0) }, "idx_votes_created"},
		{"favoritos semana", func(s *Server) *gorm.DB { return s.topsFavoritesQuery("semana", 1, 0) }, "idx_saved_created"},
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

// Las comunidades destacadas deben resolver el último bump por comunidad con
// el índice de boards, sin escanear posts por cada una.
func TestFeaturedCommunitiesUsesIndex(t *testing.T) {
	gdb := dbtest.OpenTest(t)

	sql := drySQL(t, gdb, func(s *Server) *gorm.DB { return s.featuredCommunitiesQuery(communitiesSideLimit) })
	if plan := explainPlan(t, gdb, sql); !strings.Contains(plan, "idx_posts_comm_bump") {
		t.Fatalf("destacadas debería usar idx_posts_comm_bump; plan: %s\nsql: %s", plan, sql)
	}
}

// Los comentarios de perfil (y su conteo) deben resolverse por autor sin
// escanear la tabla ni ordenar en memoria.
func TestProfileCommentsUsesIndex(t *testing.T) {
	gdb := dbtest.OpenTest(t)

	sql := drySQL(t, gdb, func(s *Server) *gorm.DB { return s.profileCommentsBase(7) })
	plan := explainPlan(t, gdb, sql)
	if !strings.Contains(plan, "idx_comments_author") {
		t.Fatalf("los comentarios de perfil deberían usar idx_comments_author; plan: %s\nsql: %s", plan, sql)
	}
	if strings.Contains(plan, "TEMP B-TREE") {
		t.Fatalf("el índice debería cubrir el orden sin sort en memoria; plan: %s\nsql: %s", plan, sql)
	}
}
