package db

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"cdc/internal/models"
)

const schemaIndexes = `
-- idx_comment_votes_user era redundante: las consultas por comentario usan la
-- PK (comment_id, user_id) como covering index (EXPLAIN verificado). El DROP
-- limpia bases ya creadas, porque CREATE INDEX IF NOT EXISTS no borra.
DROP INDEX IF EXISTS idx_comment_votes_user;
CREATE INDEX IF NOT EXISTS idx_posts_created ON posts(created_at DESC, id DESC);
CREATE INDEX IF NOT EXISTS idx_posts_popular ON posts(points DESC, id DESC);
CREATE INDEX IF NOT EXISTS idx_posts_bump ON posts(last_comment_at DESC, id DESC);
CREATE INDEX IF NOT EXISTS idx_posts_author ON posts(author_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_posts_comm ON posts(community_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_posts_comm_bump ON posts(community_id, last_comment_at DESC, id DESC);
-- idx_votes_user_created cubre las pestañas "votados ±" del perfil (filtro por
-- user_id + orden por created_at) y reemplaza a idx_votes_user; idx_votes_created
-- quedó sin consumidor tras ADR-21. Los DROP limpian bases ya creadas.
CREATE INDEX IF NOT EXISTS idx_votes_user_created ON votes(user_id, created_at DESC, post_id, value);
DROP INDEX IF EXISTS idx_votes_user;
DROP INDEX IF EXISTS idx_votes_created;
CREATE INDEX IF NOT EXISTS idx_follows_followee ON follows(followee_id);
-- la PK (user_id, community_id) cubre "mis comunidades"; este índice cubre
-- "miembros de una comunidad" y el GROUP BY community_id de /comunidades
CREATE INDEX IF NOT EXISTS idx_community_follows_comm ON community_follows(community_id);
CREATE INDEX IF NOT EXISTS idx_comments_post ON comments(post_id, created_at);
CREATE INDEX IF NOT EXISTS idx_comments_author ON comments(author_id, created_at DESC, id DESC);
CREATE INDEX IF NOT EXISTS idx_saved_user ON saved_posts(user_id, created_at DESC);
-- idx_saved_created quedó sin consumidor tras ADR-21 (el perfil ordena por
-- saved_posts.user_id + created_at): el DROP limpia bases ya creadas.
DROP INDEX IF EXISTS idx_saved_created;
CREATE INDEX IF NOT EXISTS idx_hidden_user ON hidden_posts(user_id, created_at DESC);
-- bloqueos: la PK (blocker_id, blocked_id) cubre "a quién bloqueé"; este índice
-- cubre "quién me bloqueó" (filtros de visibilidad) y el listado inverso.
CREATE INDEX IF NOT EXISTS idx_blocks_blocked ON blocks(blocked_id, created_at DESC);
-- notificaciones: listado por usuario y conteo de no leídas
CREATE INDEX IF NOT EXISTS idx_notifications_user ON notifications(user_id, created_at DESC, id DESC);
CREATE INDEX IF NOT EXISTS idx_notifications_unread ON notifications(user_id) WHERE read_at IS NULL;
-- mensajes: bandeja, conversación y no leídos
CREATE INDEX IF NOT EXISTS idx_messages_inbox ON messages(to_id, created_at DESC, id DESC);
CREATE INDEX IF NOT EXISTS idx_messages_from ON messages(from_id, to_id, created_at DESC, id DESC);
CREATE INDEX IF NOT EXISTS idx_messages_unread ON messages(to_id) WHERE read_at IS NULL;
-- visitas por día de /comunidades: suma la ventana semanal por comunidad
CREATE INDEX IF NOT EXISTS idx_community_visits_day ON community_visits(day, community_id);
-- reportes: cola de moderación (pendientes) y un reporte por usuario y objeto
CREATE INDEX IF NOT EXISTS idx_reports_pending ON reports(created_at DESC, id DESC) WHERE resolved_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS idx_reports_post ON reports(reporter_id, post_id) WHERE post_id IS NOT NULL;
CREATE UNIQUE INDEX IF NOT EXISTS idx_reports_comment ON reports(reporter_id, comment_id) WHERE comment_id IS NOT NULL;
`

// sqliteDSN agrega al DSN los pragmas que deben regir en cada conexión del
// pool: los Exec de Open solo alcanzan a la conexión en uso.
func sqliteDSN(path string) string {
	if path == ":memory:" {
		return path
	}
	sep := "?"
	if strings.Contains(path, "?") {
		sep = "&"
	}
	return path + sep + "_pragma=foreign_keys(1)"
}

func Open(path string) (*gorm.DB, error) {
	if dir := filepath.Dir(path); dir != "." && dir != "" {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return nil, fmt.Errorf("crear directorio %s: %w", dir, err)
		}
	}
	gdb, err := gorm.Open(sqlite.Open(sqliteDSN(path)), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
		// Traduce los errores del driver: los UNIQUE llegan como
		// gorm.ErrDuplicatedKey en vez de depender del texto del error.
		TranslateError: true,
	})
	if err != nil {
		return nil, fmt.Errorf("abrir sqlite: %w", err)
	}
	if path != ":memory:" {
		if err := os.Chmod(path, 0o600); err != nil {
			return nil, fmt.Errorf("permisos de %s: %w", path, err)
		}
	}
	sqlDB, err := gdb.DB()
	if err != nil {
		return nil, err
	}
	sqlDB.SetMaxOpenConns(1)
	sqlDB.SetMaxIdleConns(1)
	for _, pragma := range []string{
		"PRAGMA journal_mode=WAL",
		"PRAGMA foreign_keys=ON",
		"PRAGMA synchronous=NORMAL",
		"PRAGMA busy_timeout=5000",
	} {
		if err := gdb.Exec(pragma).Error; err != nil {
			return nil, fmt.Errorf("%s: %w", pragma, err)
		}
	}
	if err := gdb.AutoMigrate(
		&models.User{},
		&models.UserPrefs{},
		&models.Community{},
		&models.Post{},
		&models.Vote{},
		&models.Follow{},
		&models.CommunityFollow{},
		&models.Comment{},
		&models.CommentVote{},
		&models.SavedPost{},
		&models.HiddenPost{},
		&models.Block{},
		&models.CommunityVisit{},
		&models.Notification{},
		&models.Message{},
		&models.Report{},
	); err != nil {
		return nil, fmt.Errorf("automigrate: %w", err)
	}
	if err := gdb.Exec(schemaIndexes).Error; err != nil {
		return nil, fmt.Errorf("índices: %w", err)
	}
	// El backfill de last_comment_at solo escribe si hay filas pendientes: en
	// un arranque normal no toca la tabla.
	var pending int64
	if err := gdb.Raw(`SELECT COUNT(*) FROM (SELECT 1 FROM posts WHERE last_comment_at = 0 LIMIT 1)`).
		Scan(&pending).Error; err != nil {
		return nil, fmt.Errorf("verificar last_comment_at: %w", err)
	}
	if pending > 0 {
		if err := gdb.Exec("UPDATE posts SET last_comment_at = created_at WHERE last_comment_at = 0").Error; err != nil {
			return nil, fmt.Errorf("backfill last_comment_at: %w", err)
		}
	}
	return gdb, nil
}

// SyncAdmins deja is_admin en true solo para los usuarios de la lista: la
// fuente de verdad es CDC_ADMIN y se sincroniza en cada arranque (ADR-33).
func SyncAdmins(gdb *gorm.DB, usernames []string) error {
	if len(usernames) == 0 {
		return gdb.Exec(`UPDATE users SET is_admin = 0 WHERE is_admin`).Error
	}
	return gdb.Exec(`UPDATE users SET is_admin = CASE WHEN username IN ? THEN 1 ELSE 0 END`, usernames).Error
}

// Close ejecuta PRAGMA optimize (estadísticas del planner) y cierra la
// conexión; reporta ambos errores juntos y cierra siempre.
func Close(gdb *gorm.DB) error {
	optErr := gdb.Exec("PRAGMA optimize").Error
	sqlDB, err := gdb.DB()
	if err != nil {
		return errors.Join(optErr, err)
	}
	return errors.Join(optErr, sqlDB.Close())
}
