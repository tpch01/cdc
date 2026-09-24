package db_test

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"cdc/internal/db"
	"cdc/internal/dbtest"
	"cdc/internal/models"
)

func TestOpenMigratesAndIndexes(t *testing.T) {
	gdb := dbtest.OpenTest(t)

	var names []string
	if err := gdb.Raw("SELECT name FROM sqlite_master WHERE type IN ('table','index') AND name LIKE 'idx_%'").Scan(&names).Error; err != nil {
		t.Fatal(err)
	}
	for _, idx := range []string{"idx_posts_created", "idx_posts_popular", "idx_posts_bump", "idx_posts_author", "idx_posts_comm", "idx_posts_comm_bump", "idx_votes_user_created", "idx_follows_followee", "idx_community_follows_comm", "idx_comments_post", "idx_comments_author", "idx_saved_user", "idx_hidden_user", "idx_blocks_blocked", "idx_community_visits_day", "idx_notifications_user", "idx_notifications_unread", "idx_messages_inbox", "idx_messages_from", "idx_messages_unread", "idx_reports_pending", "idx_reports_post", "idx_reports_comment"} {
		if !containsIdx(names, idx) {
			t.Errorf("falta el índice %s; presentes: %v", idx, names)
		}
	}
	// Redundantes con la PK de comment_votes y con idx_votes_user_created: se
	// eliminaron y los DROP del schema deben limpiarlos también en bases ya
	// creadas.
	for _, gone := range []string{"idx_comment_votes_user", "idx_votes_user", "idx_votes_created", "idx_saved_created"} {
		if containsIdx(names, gone) {
			t.Errorf("%s no debería existir; presentes: %v", gone, names)
		}
	}
}

// CDC_ADMIN es la fuente de verdad: al arrancar, solo los de la lista quedan
// como admin.
func TestSyncAdmins(t *testing.T) {
	gdb := dbtest.OpenTest(t)
	a := models.User{Username: "ana", PasswordHash: "x", CreatedAt: models.Now(), IsAdmin: true}
	b := models.User{Username: "beto", PasswordHash: "x", CreatedAt: models.Now()}
	if err := gdb.Create(&a).Error; err != nil {
		t.Fatal(err)
	}
	if err := gdb.Create(&b).Error; err != nil {
		t.Fatal(err)
	}

	// Cada lectura usa una variable nueva: GORM combina el PK de la
	// estructura con las condiciones y una relectura reusada daría not found.
	isAdmin := func(id uint) bool {
		t.Helper()
		var u models.User
		if err := gdb.First(&u, id).Error; err != nil {
			t.Fatal(err)
		}
		return u.IsAdmin
	}

	if err := db.SyncAdmins(gdb, []string{"ana"}); err != nil {
		t.Fatal(err)
	}
	if !isAdmin(a.ID) {
		t.Error("ana debería seguir siendo admin")
	}

	// Cambiar la lista revoca al anterior y promueve al nuevo.
	if err := db.SyncAdmins(gdb, []string{"beto"}); err != nil {
		t.Fatal(err)
	}
	if isAdmin(a.ID) {
		t.Error("ana debería dejar de ser admin")
	}
	if !isAdmin(b.ID) {
		t.Error("beto debería ser admin")
	}

	// Sin admins, nadie queda con el flag.
	if err := db.SyncAdmins(gdb, nil); err != nil {
		t.Fatal(err)
	}
	var n int64
	if err := gdb.Model(&models.User{}).Where("is_admin").Count(&n).Error; err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("sin CDC_ADMIN no debería quedar ningún admin, hay %d", n)
	}
}

func TestForeignKeysEnabled(t *testing.T) {
	gdb := dbtest.OpenTest(t)
	var fk string
	if err := gdb.Raw("PRAGMA foreign_keys").Scan(&fk).Error; err != nil {
		t.Fatal(err)
	}
	if fk != "1" {
		t.Errorf("foreign_keys debería estar ON, está %q", fk)
	}
}

func TestKindCheckConstraint(t *testing.T) {
	gdb := dbtest.OpenTest(t)
	u := models.User{Username: "tester", PasswordHash: "x", CreatedAt: models.Now()}
	if err := gdb.Create(&u).Error; err != nil {
		t.Fatal(err)
	}
	bad := models.Post{AuthorID: u.ID, Kind: "medium", Content: "x", CreatedAt: models.Now()}
	if err := gdb.Create(&bad).Error; err == nil {
		t.Fatal("debería rechazar kind=medium por CHECK")
	}
}

func TestSeedIdempotente(t *testing.T) {
	gdb := dbtest.OpenTest(t)
	if err := db.Seed(gdb); err != nil {
		t.Fatal(err)
	}
	var users, posts int64
	if err := gdb.Model(&models.User{}).Count(&users).Error; err != nil {
		t.Fatal(err)
	}
	if err := gdb.Model(&models.Post{}).Count(&posts).Error; err != nil {
		t.Fatal(err)
	}
	if users == 0 || posts == 0 {
		t.Fatalf("seed vacío: users=%d posts=%d", users, posts)
	}

	if err := db.Seed(gdb); err != nil {
		t.Fatal(err)
	}
	var users2, posts2 int64
	gdb.Model(&models.User{}).Count(&users2)
	gdb.Model(&models.Post{}).Count(&posts2)
	if users2 != users || posts2 != posts {
		t.Fatalf("el segundo seed no debería duplicar filas: users %d→%d, posts %d→%d", users, users2, posts, posts2)
	}
}

// ADR-16: todo post demo se publica dentro de una comunidad.
func TestSeedPostsHaveCommunity(t *testing.T) {
	gdb := dbtest.OpenTest(t)
	if err := db.Seed(gdb); err != nil {
		t.Fatal(err)
	}
	var n int64
	if err := gdb.Model(&models.Post{}).Where("community_id IS NULL").Count(&n).Error; err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("el seed dejó %d posts sin comunidad", n)
	}
}

// El seed demo cubre las features que no se ven con posts: avisos, mensajes,
// bloqueos, ocultos, preferencias y visitas.
func TestSeedDemoData(t *testing.T) {
	gdb := dbtest.OpenTest(t)
	if err := db.Seed(gdb); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name  string
		model any
	}{
		{"avisos", &models.Notification{}},
		{"mensajes", &models.Message{}},
		{"bloqueos", &models.Block{}},
		{"ocultos", &models.HiddenPost{}},
		{"preferencias", &models.UserPrefs{}},
		{"visitas", &models.CommunityVisit{}},
	} {
		var n int64
		if err := gdb.Model(tc.model).Count(&n).Error; err != nil {
			t.Fatal(err)
		}
		if n == 0 {
			t.Errorf("el seed debería crear %s", tc.name)
		}
	}
}

// El dataset demo tiene que alcanzar para ver el tablón vivo: varias
// comunidades con contenido, hilos con respuestas y rangos variados.
func TestSeedDemoRichness(t *testing.T) {
	gdb := dbtest.OpenTest(t)
	if err := db.Seed(gdb); err != nil {
		t.Fatal(err)
	}
	count := func(model any) int64 {
		t.Helper()
		var n int64
		if err := gdb.Model(model).Count(&n).Error; err != nil {
			t.Fatal(err)
		}
		return n
	}
	for _, tc := range []struct {
		name  string
		model any
		min   int64
	}{
		{"usuarios", &models.User{}, 15},
		{"comunidades", &models.Community{}, 8},
		{"posts", &models.Post{}, 40},
		{"comentarios", &models.Comment{}, 50},
		{"votos", &models.Vote{}, 200},
	} {
		if got := count(tc.model); got < tc.min {
			t.Errorf("%s: hay %d, el demo debería tener al menos %d", tc.name, got, tc.min)
		}
	}
	var flojas int64
	if err := gdb.Raw(`SELECT COUNT(*) FROM communities c
		WHERE (SELECT COUNT(*) FROM posts p WHERE p.community_id = c.id) < 4`).Scan(&flojas).Error; err != nil {
		t.Fatal(err)
	}
	if flojas != 0 {
		t.Errorf("%d comunidades con menos de 4 posts", flojas)
	}
	// Los largos tienen que ser largos de verdad: varios párrafos, no un
	// título con dos frases.
	var cortos int64
	if err := gdb.Raw(`SELECT COUNT(*) FROM posts WHERE kind = 'long' AND LENGTH(content) < 400`).Scan(&cortos).Error; err != nil {
		t.Fatal(err)
	}
	if cortos != 0 {
		t.Errorf("%d posts largos con menos de 400 caracteres", cortos)
	}
	// Alguien tiene que llegar a Colaborador (100 puntos) y alguien quedarse en
	// Novato: si no, los rangos no se ven.
	var maxPoints, minPoints int64
	if err := gdb.Raw(`SELECT COALESCE(MAX(total), 0) FROM (SELECT SUM(points) AS total FROM posts GROUP BY author_id)`).Scan(&maxPoints).Error; err != nil {
		t.Fatal(err)
	}
	if err := gdb.Raw(`SELECT COALESCE(MIN(total), 0) FROM (SELECT SUM(points) AS total FROM posts GROUP BY author_id)`).Scan(&minPoints).Error; err != nil {
		t.Fatal(err)
	}
	if maxPoints < 100 {
		t.Errorf("ningún usuario llega a Colaborador: el máximo es %d puntos", maxPoints)
	}
	if minPoints > 9 {
		t.Errorf("ningún autor queda en Novato: el mínimo es %d puntos", minPoints)
	}
}

func TestSeedPointsConsistent(t *testing.T) {
	gdb := dbtest.OpenTest(t)
	if err := db.Seed(gdb); err != nil {
		t.Fatal(err)
	}
	type row struct {
		ID     uint
		Points int
		Sum    int
	}
	var rows []row
	gdb.Raw(`SELECT p.id, p.points, COALESCE((SELECT SUM(value) FROM votes v WHERE v.post_id = p.id), 0) AS sum
	         FROM posts p`).Scan(&rows)
	for _, r := range rows {
		if r.Points != r.Sum {
			t.Errorf("post %d: points=%d != suma votos=%d", r.ID, r.Points, r.Sum)
		}
	}
}

func TestSeedCommentPointsConsistent(t *testing.T) {
	gdb := dbtest.OpenTest(t)
	if err := db.Seed(gdb); err != nil {
		t.Fatal(err)
	}
	type row struct {
		ID     uint
		Points int
		Sum    int
	}
	var rows []row
	gdb.Raw(`SELECT c.id, c.points, COALESCE((SELECT SUM(value) FROM comment_votes v WHERE v.comment_id = c.id), 0) AS sum
	         FROM comments c`).Scan(&rows)
	for _, r := range rows {
		if r.Points != r.Sum {
			t.Errorf("comentario %d: points=%d != suma votos=%d", r.ID, r.Points, r.Sum)
		}
	}
}

func containsIdx(xs []string, s string) bool {
	for _, x := range xs {
		if strings.TrimSpace(x) == s {
			return true
		}
	}
	return false
}

func TestCloseOptimizesAndCloses(t *testing.T) {
	gdb := dbtest.OpenTest(t)
	sqlDB, err := gdb.DB()
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Close(gdb); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if err := sqlDB.Ping(); err == nil {
		t.Fatal("la conexión debería estar cerrada después de Close")
	}
}

func TestForeignKeysEnabledOnNewConnections(t *testing.T) {
	gdb, err := db.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close(gdb) })
	sqlDB, err := gdb.DB()
	if err != nil {
		t.Fatal(err)
	}
	// Sin conexiones idle, la próxima Conn() abre una conexión nueva, que debe
	// heredar el pragma desde el DSN y no solo desde los Exec de Open.
	sqlDB.SetMaxIdleConns(0)
	ctx := context.Background()
	first, err := sqlDB.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	first.Close()

	conn, err := sqlDB.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	var fk int
	if err := conn.QueryRowContext(ctx, "PRAGMA foreign_keys").Scan(&fk); err != nil {
		t.Fatal(err)
	}
	if fk != 1 {
		t.Fatalf("foreign_keys debería estar ON en conexiones nuevas, está %d", fk)
	}
}
