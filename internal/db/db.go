package db

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"cdc/internal/models"
)

const schemaIndexes = `
CREATE INDEX IF NOT EXISTS idx_posts_created ON posts(created_at DESC, id DESC);
CREATE INDEX IF NOT EXISTS idx_posts_popular ON posts(points DESC, id DESC);
CREATE INDEX IF NOT EXISTS idx_posts_bump ON posts(last_comment_at DESC, id DESC);
CREATE INDEX IF NOT EXISTS idx_posts_author ON posts(author_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_posts_comm ON posts(community_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_votes_user ON votes(user_id);
CREATE INDEX IF NOT EXISTS idx_follows_followee ON follows(followee_id);
CREATE INDEX IF NOT EXISTS idx_comments_post ON comments(post_id, created_at);
CREATE INDEX IF NOT EXISTS idx_comment_votes_user ON comment_votes(user_id);
CREATE INDEX IF NOT EXISTS idx_saved_user ON saved_posts(user_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_hidden_user ON hidden_posts(user_id, created_at DESC);
`

func Open(path string) (*gorm.DB, error) {
	if dir := filepath.Dir(path); dir != "." && dir != "" {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return nil, fmt.Errorf("crear directorio %s: %w", dir, err)
		}
	}
	gdb, err := gorm.Open(sqlite.Open(path), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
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
		&models.Community{},
		&models.Post{},
		&models.Vote{},
		&models.Follow{},
		&models.CommunityFollow{},
		&models.Comment{},
		&models.CommentVote{},
		&models.SavedPost{},
		&models.HiddenPost{},
	); err != nil {
		return nil, fmt.Errorf("automigrate: %w", err)
	}
	if err := gdb.Exec(schemaIndexes).Error; err != nil {
		return nil, fmt.Errorf("índices: %w", err)
	}
	if err := gdb.Exec("UPDATE posts SET last_comment_at = created_at WHERE last_comment_at = 0").Error; err != nil {
		return nil, fmt.Errorf("backfill last_comment_at: %w", err)
	}
	return gdb, nil
}

func OpenTest(t *testing.T) *gorm.DB {
	t.Helper()
	gdb, err := Open(":memory:")
	if err != nil {
		t.Fatalf("abrir db de test: %v", err)
	}
	t.Cleanup(func() { _ = Close(gdb) })
	return gdb
}

// Close ejecuta PRAGMA optimize (estadísticas del planner) y cierra la conexión.
func Close(gdb *gorm.DB) error {
	if err := gdb.Exec("PRAGMA optimize").Error; err != nil {
		return fmt.Errorf("pragma optimize: %w", err)
	}
	sqlDB, err := gdb.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}
