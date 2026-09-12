# cdc — Red Social Retro (Taringa/identi.io híbrido) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Construir una red social híbrida (microblogging + posts largos con votos/comunidades) llamada "cdc", con estética retro flat (naranja damasco, bordes cuadrados), máxima liviandad y optimización, completamente documentada.

**Architecture:** Go backend (net/http stdlib + GORM + SQLite WAL) que renderiza HTML server-side con html/template (embebido vía `go:embed` en un binario único). HTMX maneja las 4 interacciones dinámicas (votar, seguir, cargar más, comentar). Tailwind v4 (CLI standalone, sin Node) genera un CSS de solo clases usadas. Sesiones stateless (cookie firmada HMAC) y CSRF token por usuario.

**Tech Stack:** Go ≥1.22 (se usa 1.27), GORM v2 + `github.com/glebarez/sqlite` (pure Go, sin CGO), `golang.org/x/crypto` (argon2id), html/template stdlib, HTMX 2.x vendored, Tailwind CSS v4 CLI standalone, SQLite (WAL).

## Global Constraints

- Sitio llamado **cdc**; UI 100% en español.
- Paleta (tokens Tailwind): damasco `#F4A259`, naranja `#E86A17`, blanco `#FFFFFF`, crema `#FFF7EE`, tinta `#1A1A1A`. **Bordes cuadrados** (sin border-radius), colores sólidos, sin gradientes ni sombras.
- Límites de validación: username `^[a-z0-9_]{3,20}$` (normalizado a minúsculas), password ≥ 8 chars, post corto ≤ 300 runes, título ≤ 120 runes, post largo ≤ 10000 runes, comentario ≤ 1000 runes, bio ≤ 200 runes.
- SQLite: `journal_mode=WAL`, `foreign_keys=ON`, `synchronous=NORMAL`, `busy_timeout=5000`, `MaxOpenConns=1`.
- Puntos denormalizados en `posts.points`; el voto y el ajuste de puntos van en la **misma transacción GORM**.
- Migraciones: GORM AutoMigrate (solo agrega, nunca borra). Índices vía `CREATE INDEX IF NOT EXISTS` explícitos.
- Sesión: cookie `cdc_session` firmada con HMAC-SHA256, `HttpOnly`, `SameSite=Lax`, TTL 30 días. Secreto de `CDC_SECRET` (default dev con warning).
- CSRF: token = `hex(HMAC-SHA256(secret, userID))`, validado en todo POST autenticado (campo `csrf` o header `X-CSRF-Token`).
- Interacciones HTMX: voto (`POST /posts/{id}/vote`), seguir (`POST /users/{username}/follow`), cargar más (`GET /?tab&cursor` con `HX-Request`), comentar (redirect 303, sin HTMX).
- Env vars: `CDC_PORT` (8080), `CDC_DB_PATH` (data/cdc.db), `CDC_SECRET`.
- Tests con stdlib `testing`, DB en memoria `:memory:`, handlers con `httptest` + cookie jar. TDD: test primero, commit por tarea.
- Sin emojis, sin JS frameworks, sin dependencias de runtime externas. `go:embed` de templates y static en paquete `cdc/web`.

---

### Task 1: Setup del proyecto

**Files:**
- Create: `go.mod`, `go.sum`, `Makefile`, `.gitignore`
- Create: `docs/superpowers/plans/2026-09-12-comunidad-retro.md` (este documento)
- Vendor: `web/static/js/htmx.min.js` (HTMX 2.x), `tools/tailwindcss` (CLI standalone arm64)

**Interfaces:**
- Consumes: Go 1.27.1 instalado vía Homebrew (`brew install go`).
- Produces: módulo Go `cdc` con dependencias `gorm.io/gorm`, `github.com/glebarez/sqlite`, `golang.org/x/crypto`; Makefile con targets `css`, `build`, `run`, `test`, `vet`, `fmt`, `tidy`, `clean`.

- [ ] **Step 1: Instalar Go**
  Run: `brew install go`
  Expected: `go version go1.27.1 darwin/arm64`

- [ ] **Step 2: Inicializar git y estructura**
  Run: `git init -b main && mkdir -p cmd/server internal/{config,models,db,auth,http} web/{templates/partials,static/css,static/js} docs/superpowers/plans tools data`
  Expected: repositorio y directorios creados.

- [ ] **Step 3: Escribir `.gitignore`**

```gitignore
/cdc
/data/
/tools/
*.db
*.db-wal
*.db-shm
.DS_Store
```

- [ ] **Step 4: Escribir `Makefile`**

```makefile
GO      := go
TAILWIND_URL := https://github.com/tailwindlabs/tailwindcss/releases/latest/download/tailwindcss-macos-arm64
TAILWIND := tools/tailwindcss

.PHONY: all css build run test vet fmt tidy clean

all: build

tools/tailwindcss:
	@mkdir -p tools
	curl -sL $(TAILWIND_URL) -o $(TAILWIND)
	chmod +x $(TAILWIND)

css: tools/tailwindcss
	./$(TAILWIND) -i web/static/css/input.css -o web/static/css/style.css --minify

build: css
	$(GO) build -o cdc ./cmd/server

run: build
	./cdc

test: css
	$(GO) test ./...

vet: css
	$(GO) vet ./...

fmt:
	$(GO) fmt ./...

tidy:
	$(GO) mod tidy

clean:
	rm -f cdc web/static/css/style.css
```

- [ ] **Step 5: Descargar herramientas vendored**

```bash
go mod init cdc
go get gorm.io/gorm github.com/glebarez/sqlite golang.org/x/crypto && go mod tidy
make tools/tailwindcss
curl -sL https://unpkg.com/htmx.org@2/dist/htmx.min.js -o web/static/js/htmx.min.js
```

- [ ] **Step 6: Commit**

```bash
git add -A
git commit -m "chore: scaffold del proyecto (go, makefile, htmx, tailwind)"
```

---

### Task 2: Modelos + capa de base de datos (con tests)

**Files:**
- Create: `internal/models/models.go`
- Create: `internal/db/db.go`
- Create: `internal/db/seed.go`
- Test: `internal/db/db_test.go`

**Interfaces:**
- Consumes: módulo `cdc`, GORM, driver `glebarez/sqlite`.
- Produces:
  - `models.User{ID uint; Username string; PasswordHash string; Bio string; CreatedAt int64}`
  - `models.Community{ID uint; Slug string; Name string; Description string; CreatedAt int64}`
  - `models.Post{ID uint; AuthorID uint; Kind string; Title string; Content string; CommunityID *uint; Points int; CreatedAt int64}`
  - `models.Vote{PostID, UserID uint; Value int; CreatedAt int64}` (PK compuesta)
  - `models.Follow{FollowerID, FolloweeID uint; CreatedAt int64}` (PK compuesta)
  - `models.Comment{ID, PostID, AuthorID uint; Content string; CreatedAt int64}`
  - `models.Now() int64`
  - `db.Open(path string) (*gorm.DB, error)` — abre, PRAGMAs, AutoMigrate, índices.
  - `db.OpenTest(t *testing.T) *gorm.DB` — `:memory:` para tests.
  - `db.Seed(gdb *gorm.DB) error` — idempotente (no-op si hay usuarios).

- [ ] **Step 1: Escribir el test que falla**

```go
// internal/db/db_test.go
package db

import (
	"strings"
	"testing"

	"gorm.io/gorm"

	"cdc/internal/models"
)

func TestOpenMigratesAndIndexes(t *testing.T) {
	gdb := OpenTest(t)

	var names []string
	if err := gdb.Raw("SELECT name FROM sqlite_master WHERE type IN ('table','index') AND name LIKE 'idx_%'").Scan(&names).Error; err != nil {
		t.Fatal(err)
	}
	for _, idx := range []string{"idx_posts_created", "idx_posts_popular", "idx_posts_author", "idx_posts_comm", "idx_votes_user", "idx_follows_followee", "idx_follows_follower", "idx_comments_post"} {
		if !contains(names, idx) {
			t.Errorf("falta el índice %s; presentes: %v", idx, names)
		}
	}
}

func TestForeignKeysEnabled(t *testing.T) {
	gdb := OpenTest(t)
	var fk string
	if err := gdb.Raw("PRAGMA foreign_keys").Scan(&fk).Error; err != nil {
		t.Fatal(err)
	}
	if fk != "1" {
		t.Errorf("foreign_keys debería estar ON, está %q", fk)
	}
}

func TestKindCheckConstraint(t *testing.T) {
	gdb := OpenTest(t)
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
	gdb := OpenTest(t)
	if err := Seed(gdb); err != nil {
		t.Fatal(err)
	}
	if err := Seed(gdb); err != nil {
		t.Fatal(err)
	}
	var users, posts int64
	gdb.Model(&models.User{}).Count(&users)
	gdb.Model(&models.Post{}).Count(&posts)
	if users == 0 || posts == 0 {
		t.Fatalf("seed vacío: users=%d posts=%d", users, posts)
	}
}

func TestSeedPointsConsistent(t *testing.T) {
	gdb := OpenTest(t)
	if err := Seed(gdb); err != nil {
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

func contains(xs []string, s string) bool {
	for _, x := range xs {
		if strings.TrimSpace(x) == s {
			return true
		}
	}
	return false
}
```

- [ ] **Step 2: Correr el test para verlo fallar**

Run: `go test ./internal/db/`
Expected: FAIL (no compila: paquetes no existen).

- [ ] **Step 3: Escribir `internal/models/models.go`**

```go
package models

import "time"

type User struct {
	ID           uint   `gorm:"primaryKey"`
	Username     string `gorm:"uniqueIndex;not null;size:20"`
	PasswordHash string `gorm:"not null"`
	Bio          string `gorm:"not null;default:''"`
	CreatedAt    int64  `gorm:"not null"`
}

type Community struct {
	ID          uint   `gorm:"primaryKey"`
	Slug        string `gorm:"uniqueIndex;not null;size:40"`
	Name        string `gorm:"not null;size:60"`
	Description string `gorm:"not null;default:''"`
	CreatedAt   int64  `gorm:"not null"`
}

type Post struct {
	ID          uint   `gorm:"primaryKey"`
	AuthorID    uint   `gorm:"not null"`
	Kind        string `gorm:"not null;size:5;check:kind_chk,kind IN ('short','long')"`
	Title       string `gorm:"size:120"`
	Content     string `gorm:"not null"`
	CommunityID *uint
	Points      int  `gorm:"not null;default:0"`
	CreatedAt   int64 `gorm:"not null"`
}

type Vote struct {
	PostID    uint  `gorm:"primaryKey"`
	UserID    uint  `gorm:"primaryKey"`
	Value     int   `gorm:"not null;check:value_chk,value IN (-1,1)"`
	CreatedAt int64 `gorm:"not null"`
}

type Follow struct {
	FollowerID uint  `gorm:"primaryKey;check:self_chk,follower_id <> followee_id"`
	FolloweeID uint  `gorm:"primaryKey"`
	CreatedAt  int64 `gorm:"not null"`
}

type Comment struct {
	ID        uint   `gorm:"primaryKey"`
	PostID    uint   `gorm:"not null"`
	AuthorID  uint   `gorm:"not null"`
	Content   string `gorm:"not null;check:content_len,length(content) <= 1000"`
	CreatedAt int64  `gorm:"not null"`
}

func Now() int64 { return time.Now().Unix() }
```

- [ ] **Step 4: Escribir `internal/db/db.go`**

```go
package db

import (
	"fmt"
	"testing"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"cdc/internal/models"
)

const schemaIndexes = `
CREATE INDEX IF NOT EXISTS idx_posts_created ON posts(created_at DESC, id DESC);
CREATE INDEX IF NOT EXISTS idx_posts_popular ON posts(points DESC, id DESC);
CREATE INDEX IF NOT EXISTS idx_posts_author ON posts(author_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_posts_comm ON posts(community_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_votes_user ON votes(user_id);
CREATE INDEX IF NOT EXISTS idx_follows_followee ON follows(followee_id);
CREATE INDEX IF NOT EXISTS idx_follows_follower ON follows(follower_id);
CREATE INDEX IF NOT EXISTS idx_comments_post ON comments(post_id, created_at);
`

func Open(path string) (*gorm.DB, error) {
	gdb, err := gorm.Open(sqlite.Open(path), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	})
	if err != nil {
		return nil, fmt.Errorf("abrir sqlite: %w", err)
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
	if err := gdb.AutoMigrate(&models.User{}, &models.Community{}, &models.Post{}, &models.Vote{}, &models.Follow{}, &models.Comment{}); err != nil {
		return nil, fmt.Errorf("automigrate: %w", err)
	}
	if err := gdb.Exec(schemaIndexes).Error; err != nil {
		return nil, fmt.Errorf("índices: %w", err)
	}
	return gdb, nil
}

func OpenTest(t *testing.T) *gorm.DB {
	t.Helper()
	gdb, err := Open(":memory:")
	if err != nil {
		t.Fatalf("abrir db de test: %v", err)
	}
	return gdb
}
```

- [ ] **Step 5: Escribir `internal/db/seed.go`**

```go
package db

import (
	"fmt"
	"log"
	"time"

	"gorm.io/gorm"

	"cdc/internal/auth"
	"cdc/internal/models"
)

func Seed(gdb *gorm.DB) error {
	var count int64
	if err := gdb.Model(&models.User{}).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	log.Println("seed: creando datos demo")
	now := models.Now()
	hash, err := auth.HashPassword("demo1234")
	if err != nil {
		return err
	}
	users := []models.User{
		{Username: "admin", PasswordHash: hash, Bio: "El fundador de esta movida.", CreatedAt: now - 86400*60},
		{Username: "retro", PasswordHash: hash, Bio: "Todo tiempo pasado fue mejor.", CreatedAt: now - 86400*55},
		{Username: "pixel", PasswordHash: hash, Bio: "Diseño de 8 bits.", CreatedAt: now - 86400*50},
		{Username: "tecla", PasswordHash: hash, Bio: "Escribo código y errores.", CreatedAt: now - 86400*45},
		{Username: "dama", PasswordHash: hash, Bio: "Música, arte y damascos.", CreatedAt: now - 86400*40},
		{Username: "gato", PasswordHash: hash, Bio: "Miau.", CreatedAt: now - 86400*35},
	}
	if err := gdb.Create(&users).Error; err != nil {
		return err
	}
	communities := []models.Community{
		{Slug: "tecnologia", Name: "Tecnología", Description: "Gadgets, hardware y futuro.", CreatedAt: now - 86400*60},
		{Slug: "programacion", Name: "Programación", Description: "Código, bugs y café.", CreatedAt: now - 86400*60},
		{Slug: "musica", Name: "Música", Description: "Discos, vinilos y ruido.", CreatedAt: now - 86400*60},
		{Slug: "arte", Name: "Arte", Description: "Píxeles, pinceles y cartón.", CreatedAt: now - 86400*60},
	}
	if err := gdb.Create(&communities).Error; err != nil {
		return err
	}
	t := func(h int) int64 { return now - int64(h)*3600 }
	posts := []models.Post{
		{AuthorID: users[0].ID, Kind: "long", Title: "Bienvenidos a cdc", Content: "Esta es una comunidad retro...", CommunityID: &communities[0].ID, CreatedAt: t(48)},
		{AuthorID: users[1].ID, Kind: "short", Content: "¿Alguien más extraña el internet de los 2000?", CreatedAt: t(47)},
		{AuthorID: users[2].ID, Kind: "short", Content: "Terminé el sprite de mi juego. 16 colores, como debe ser.", CreatedAt: t(46)},
		{AuthorID: users[3].ID, Kind: "long", Title: "Go vs Python para un sitio liviano", Content: "Después de este proyecto, no vuelvo atrás...", CommunityID: &communities[1].ID, CreatedAt: t(45)},
		{AuthorID: users[4].ID, Kind: "long", Title: "Los mejores discos de 1979", Content: "Una lista que no te podés perder...", CommunityID: &communities[2].ID, CreatedAt: t(40)},
		{AuthorID: users[5].ID, Kind: "short", Content: "miau miau miau", CreatedAt: t(39)},
		{AuthorID: users[1].ID, Kind: "short", Content: "La web 2.0 fue un error. La 1.0 era perfecta.", CreatedAt: t(38)},
		{AuthorID: users[2].ID, Kind: "long", Title: "Pixel art en la terminal", Content: "Con caracteres bloque se puede hacer de todo...", CommunityID: &communities[3].ID, CreatedAt: t(30)},
		{AuthorID: users[3].ID, Kind: "short", Content: "SQLite no necesita permiso para ser genial.", CreatedAt: t(29)},
		{AuthorID: users[4].ID, Kind: "short", Content: "El damasco es el color más infravalorado.", CreatedAt: t(28)},
		{AuthorID: users[0].ID, Kind: "short", Content: "Voten posts, sigan usuarios, armen su timeline.", CreatedAt: t(20)},
		{AuthorID: users[2].ID, Kind: "short", Content: "Prueben el modo sin red: todo carga igual.", CreatedAt: t(19)},
		{AuthorID: users[1].ID, Kind: "long", Title: "Guía: armar una página retro", Content: "Colores sólidos, bordes cuadrados y cero JavaScript...", CommunityID: &communities[0].ID, CreatedAt: t(12)},
		{AuthorID: users[5].ID, Kind: "short", Content: "Dormí 18 horas. Productividad máxima.", CreatedAt: t(8)},
		{AuthorID: users[3].ID, Kind: "long", Title: "Índices y WAL: lo que aprendí", Content: "Nunca más una app sin índices explícitos...", CommunityID: &communities[1].ID, CreatedAt: t(3)},
	}
	if err := gdb.Create(&posts).Error; err != nil {
		return err
	}
	votes := []models.Vote{
		{PostID: posts[0].ID, UserID: users[1].ID, Value: 1, CreatedAt: t(47)},
		{PostID: posts[0].ID, UserID: users[2].ID, Value: 1, CreatedAt: t(47)},
		{PostID: posts[0].ID, UserID: users[3].ID, Value: 1, CreatedAt: t(46)},
		{PostID: posts[1].ID, UserID: users[0].ID, Value: 1, CreatedAt: t(46)},
		{PostID: posts[1].ID, UserID: users[4].ID, Value: -1, CreatedAt: t(45)},
		{PostID: posts[3].ID, UserID: users[0].ID, Value: 1, CreatedAt: t(44)},
		{PostID: posts[3].ID, UserID: users[2].ID, Value: 1, CreatedAt: t(44)},
		{PostID: posts[4].ID, UserID: users[1].ID, Value: 1, CreatedAt: t(39)},
		{PostID: posts[4].ID, UserID: users[5].ID, Value: 1, CreatedAt: t(39)},
		{PostID: posts[5].ID, UserID: users[4].ID, Value: 1, CreatedAt: t(38)},
		{PostID: posts[7].ID, UserID: users[3].ID, Value: 1, CreatedAt: t(29)},
		{PostID: posts[7].ID, UserID: users[1].ID, Value: 1, CreatedAt: t(29)},
		{PostID: posts[12].ID, UserID: users[2].ID, Value: 1, CreatedAt: t(11)},
		{PostID: posts[12].ID, UserID: users[3].ID, Value: 1, CreatedAt: t(11)},
	}
	if err := gdb.Create(&votes).Error; err != nil {
		return err
	}
	// Recalcula points para garantizar consistencia con los votos.
	if err := gdb.Exec(`UPDATE posts SET points = COALESCE((SELECT SUM(value) FROM votes WHERE votes.post_id = posts.id), 0)`).Error; err != nil {
		return err
	}
	follows := []models.Follow{
		{FollowerID: users[1].ID, FolloweeID: users[0].ID, CreatedAt: t(46)},
		{FollowerID: users[2].ID, FolloweeID: users[1].ID, CreatedAt: t(45)},
		{FollowerID: users[3].ID, FolloweeID: users[4].ID, CreatedAt: t(40)},
		{FollowerID: users[4].ID, FolloweeID: users[1].ID, CreatedAt: t(40)},
	}
	if err := gdb.Create(&follows).Error; err != nil {
		return err
	}
	comments := []models.Comment{
		{PostID: posts[0].ID, AuthorID: users[1].ID, Content: "¡Buena idea la paleta damasco!", CreatedAt: t(47)},
		{PostID: posts[0].ID, AuthorID: users[2].ID, Content: "¿Y el modo oscuro? No, mentira, todo sólido.", CreatedAt: t(46)},
		{PostID: posts[3].ID, AuthorID: users[0].ID, Content: "Coincido: un binario solo, sin runtime.", CreatedAt: t(44)},
		{PostID: posts[12].ID, AuthorID: users[4].ID, Content: "Aplicando la guía a mi página ya.", CreatedAt: t(11)},
	}
	if err := gdb.Create(&comments).Error; err != nil {
		return err
	}
	_ = fmt.Sprintf // (mantiene fmt si se quita algún uso futuro)
	return nil
}

var _ = time.Now
```

- [ ] **Step 6: Correr los tests hasta que pasen**

Run: `go test ./internal/db/ -v`
Expected: PASS (5 tests). Si falla el CHECK de `kind`, verificar que AutoMigrate emitió las constraints (prueba manual: `sqlite3 :memory: "CREATE TABLE ..."` no aplica; usar `PRAGMA index_list` e inspección de `sqlite_master`).

- [ ] **Step 7: Commit**

```bash
git add internal/ && git commit -m "feat: modelos y capa de base de datos con seed"
```

---

### Task 3: Autenticación (argon2, cookies HMAC, CSRF) (con tests)

**Files:**
- Create: `internal/auth/auth.go`
- Test: `internal/auth/auth_test.go`

**Interfaces:**
- Consumes: `golang.org/x/crypto`.
- Produces:
  - `auth.CookieName = "cdc_session"`, `auth.SessionTTL = 30 * 24 * time.Hour`
  - `auth.HashPassword(password string) (string, error)`
  - `auth.VerifyPassword(encoded, password string) bool`
  - `auth.SignSession(secret []byte, userID uint, ttl time.Duration) (string, error)`
  - `auth.VerifySession(secret []byte, token string) (auth.Session, bool)` — `Session{UserID uint; Expires int64}`
  - `auth.CSRFToken(secret []byte, userID uint) string`
  - `auth.ValidCSRF(secret []byte, userID uint, token string) bool`

- [ ] **Step 1: Escribir el test que falla**

```go
// internal/auth/auth_test.go
package auth

import (
	"testing"
	"time"
)

func TestPasswordRoundtrip(t *testing.T) {
	h, err := HashPassword("supersecreto")
	if err != nil {
		t.Fatal(err)
	}
	if !VerifyPassword(h, "supersecreto") {
		t.Fatal("debería verificar la contraseña correcta")
	}
	if VerifyPassword(h, "incorrecta") {
		t.Fatal("no debería verificar una contraseña distinta")
	}
	if VerifyPassword("hash inválido", "x") {
		t.Fatal("no debería aceptar hashes inválidos")
	}
}

func TestSessionSignVerify(t *testing.T) {
	secret := []byte("test-secret")
	token, err := SignSession(secret, 42, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	s, ok := VerifySession(secret, token)
	if !ok || s.UserID != 42 {
		t.Fatalf("sesión inválida: %+v ok=%v", s, ok)
	}
}

func TestSessionTamperDetected(t *testing.T) {
	secret := []byte("test-secret")
	token, _ := SignSession(secret, 42, time.Hour)
	tampered := token[:len(token)-3] + "abc"
	if _, ok := VerifySession(secret, tampered); ok {
		t.Fatal("un token manipulado no debería verificar")
	}
	if _, ok := VerifySession([]byte("otro-secret"), token); ok {
		t.Fatal("un secreto distinto no debería verificar")
	}
}

func TestSessionExpired(t *testing.T) {
	secret := []byte("test-secret")
	token, err := SignSession(secret, 1, -time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := VerifySession(secret, token); ok {
		t.Fatal("una sesión vencida no debería verificar")
	}
}

func TestCSRF(t *testing.T) {
	secret := []byte("test-secret")
	if !ValidCSRF(secret, 7, CSRFToken(secret, 7)) {
		t.Fatal("token válido debería pasar")
	}
	if ValidCSRF(secret, 7, CSRFToken(secret, 8)) {
		t.Fatal("token de otro usuario no debería pasar")
	}
	if ValidCSRF(secret, 7, "basura") {
		t.Fatal("basura no debería pasar")
	}
}
```

- [ ] **Step 2: Correr el test para verlo fallar**
  Run: `go test ./internal/auth/`
  Expected: FAIL (no compila).

- [ ] **Step 3: Escribir `internal/auth/auth.go`**

```go
package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"golang.org/x/crypto/argon2"
)

const (
	CookieName = "cdc_session"
	SessionTTL = 30 * 24 * time.Hour
)

const (
	argonTime    = 3
	argonMemory  = 64 * 1024
	argonThreads = 4
	argonKeyLen  = 32
	argonSaltLen = 16
)

func HashPassword(password string) (string, error) {
	salt := make([]byte, argonSaltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	key := argon2.IDKey([]byte(password), salt, argonTime, argonMemory, argonThreads, argonKeyLen)
	return fmt.Sprintf("argon2id$m=%d,t=%d,p=%d$%s$%s",
		argonMemory, argonTime, argonThreads,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(key)), nil
}

func VerifyPassword(encoded, password string) bool {
	parts := strings.Split(encoded, "$")
	if len(parts) != 4 || parts[0] != "argon2id" {
		return false
	}
	var m, t, p uint64
	if _, err := fmt.Sscanf(parts[1], "m=%d,t=%d,p=%d", &m, &t, &p); err != nil {
		return false
	}
	salt, err := base64.RawStdEncoding.DecodeString(parts[2])
	if err != nil {
		return false
	}
	want, err := base64.RawStdEncoding.DecodeString(parts[3])
	if err != nil {
		return false
	}
	got := argon2.IDKey([]byte(password), salt, uint32(t), uint32(m), uint8(p), uint32(len(want)))
	return hmac.Equal(got, want)
}

type Session struct {
	UserID  uint
	Expires int64
}

func SignSession(secret []byte, userID uint, ttl time.Duration) (string, error) {
	raw, err := json.Marshal(Session{UserID: userID, Expires: time.Now().Add(ttl).Unix()})
	if err != nil {
		return "", err
	}
	payload := base64.RawURLEncoding.EncodeToString(raw)
	mac := hmacSHA256(secret, payload)
	return payload + "." + base64.RawURLEncoding.EncodeToString(mac), nil
}

func VerifySession(secret []byte, token string) (Session, bool) {
	parts := strings.Split(token, ".")
	if len(parts) != 2 {
		return Session{}, false
	}
	want := base64.RawURLEncoding.EncodeToString(hmacSHA256(secret, parts[0]))
	if !hmac.Equal([]byte(want), []byte(parts[1])) {
		return Session{}, false
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return Session{}, false
	}
	var s Session
	if err := json.Unmarshal(raw, &s); err != nil {
		return Session{}, false
	}
	if s.Expires < time.Now().Unix() {
		return Session{}, false
	}
	return s, true
}

func CSRFToken(secret []byte, userID uint) string {
	var buf [8]byte
	binary.BigEndian.PutUint64(buf[:], uint64(userID))
	return hex.EncodeToString(hmacSHA256(secret, buf[:]))
}

func ValidCSRF(secret []byte, userID uint, token string) bool {
	return hmac.Equal([]byte(CSRFToken(secret, userID)), []byte(token))
}

func hmacSHA256(secret []byte, data string) []byte {
	m := hmac.New(sha256.New, secret)
	m.Write([]byte(data))
	return m.Sum(nil)
}
```

- [ ] **Step 4: Correr los tests hasta que pasen**
  Run: `go test ./internal/auth/ -v`
  Expected: PASS (5 tests).

- [ ] **Step 5: Commit**

```bash
git add internal/auth/ && git commit -m "feat: autenticación argon2, sesiones HMAC y CSRF"
```

---

### Task 4: Base visual retro (Tailwind tema + layout) 

**Files:**
- Create: `web/embed.go` (paquete `web` con `go:embed`)
- Create: `web/static/css/input.css` (tema Tailwind v4)
- Create: `web/templates/base.html` (layout), `web/templates/index.html`, `web/templates/login.html`, `web/templates/register.html`, `web/templates/post.html`, `web/templates/profile.html`, `web/templates/community.html`
- Create: `web/templates/partials/post_card.html`, `partials/vote.html`, `partials/feed_items.html`, `partials/composer.html`, `partials/comment.html`, `partials/follow_button.html`
- Modify: `Makefile` (target `css` ya definido), `.gitignore` (quitar `web/static/css/style.css`)

**Interfaces:**
- Consumes: `cdc/web` (paquete con FS embebidas `web.Templates`, `web.Static`).
- Produces: `style.css` minificado con tokens de tema; sistema de templates con `{{define "layout"}}`, `{{define "content"}}` por página y partials `post_card`, `vote`, `feed_items`, `composer`, `comment`, `follow_button`.

- [ ] **Step 1: Escribir `web/embed.go`**

```go
// Package web embebe templates y estáticos para un binario autocontenido.
package web

import "embed"

//go:embed templates
var Templates embed.FS

//go:embed static/css/style.css static/js/htmx.min.js
var Static embed.FS
```

- [ ] **Step 2: Escribir `web/static/css/input.css`**

```css
@import "tailwindcss";

@theme {
  --color-damasco: #F4A259;
  --color-naranja: #E86A17;
  --color-crema: #FFF7EE;
  --color-tinta: #1A1A1A;
  --font-sans: system-ui, -apple-system, "Segoe UI", Roboto, sans-serif;
  --font-mono: ui-monospace, SFMono-Regular, Menlo, monospace;
}
```

- [ ] **Step 3: Generar y verificar el CSS**
  Run: `make css && wc -c web/static/css/style.css`
  Expected: archivo minificado existente (< 20KB), `.gitignore` modificado para **no** ignorarlo (se commitea para que `go:embed` siempre compile).

- [ ] **Step 4: Escribir `web/templates/base.html`**

```html
{{define "layout"}}<!doctype html>
<html lang="es">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>{{.Title}} — cdc</title>
<meta name="csrf" content="{{.CSRF}}">
<link rel="stylesheet" href="/static/css/style.css">
<script src="/static/js/htmx.min.js" defer></script>
</head>
<body class="bg-crema text-tinta font-sans">
<header class="bg-damasco border-b-4 border-tinta">
  <div class="max-w-4xl mx-auto px-4 py-3 flex items-center justify-between">
    <a href="/" class="font-mono font-bold text-2xl tracking-tight">cdc<span class="text-naranja">.</span></a>
    <nav class="flex items-center gap-4 font-mono text-sm">
      {{if .User}}
      <a href="/u/{{.User.Username}}" class="border-2 border-tinta bg-white px-2 py-1">@{{.User.Username}}</a>
      <form method="post" action="/logout" class="inline">
        <input type="hidden" name="csrf" value="{{.CSRF}}">
        <button class="border-2 border-tinta px-2 py-1 hover:bg-crema">salir</button>
      </form>
      {{else}}
      <a href="/login" class="border-2 border-tinta px-2 py-1 hover:bg-crema">ingresar</a>
      <a href="/register" class="border-2 border-tinta bg-white px-2 py-1 font-bold">registrarse</a>
      {{end}}
    </nav>
  </div>
</header>
<main class="max-w-4xl mx-auto px-4 py-6">
{{template "content" .}}
</main>
<footer class="max-w-4xl mx-auto px-4 pb-8 font-mono text-xs text-tinta/70">
  cdc — comunidad retro · Go + SQLite + HTMX
</footer>
</body>
</html>{{end}}
```

- [ ] **Step 5: Escribir los partials**

`web/templates/partials/vote.html`:
```html
{{define "vote"}}
<div id="vote-{{.Post.ID}}" class="flex items-center gap-1 font-mono">
  <form hx-post="/posts/{{.Post.ID}}/vote?dir=up" hx-target="#vote-{{.Post.ID}}" hx-swap="outerHTML">
    <input type="hidden" name="csrf" value="{{.CSRF}}">
    <button {{if or (not .Me) (eq .Post.MyVote 1)}}disabled{{end}}
      class="w-8 h-8 border-2 border-tinta text-sm {{if eq .Post.MyVote 1}}bg-naranja text-white{{else}}bg-white{{end}}">▲</button>
  </form>
  <span class="px-2 text-lg font-bold {{if lt .Post.Points 0}}text-naranja{{end}}">{{num .Post.Points}}</span>
  <form hx-post="/posts/{{.Post.ID}}/vote?dir=down" hx-target="#vote-{{.Post.ID}}" hx-swap="outerHTML">
    <input type="hidden" name="csrf" value="{{.CSRF}}">
    <button {{if or (not .Me) (eq .Post.MyVote -1)}}disabled{{end}}
      class="w-8 h-8 border-2 border-tinta text-sm {{if eq .Post.MyVote -1}}bg-naranja text-white{{else}}bg-white{{end}}">▼</button>
  </form>
</div>
{{end}}
```

`web/templates/partials/post_card.html`:
```html
{{define "post_card"}}
<article class="border-2 border-tinta bg-white p-4 mb-4">
  <div class="flex items-center gap-2 font-mono text-xs text-tinta/70 mb-2">
    <img src="{{avatar .Post.AuthorUsername}}" alt="" width="20" height="20" class="border border-tinta">
    <a href="/u/{{.Post.AuthorUsername}}" class="font-bold text-tinta">@{{.Post.AuthorUsername}}</a>
    <span>·</span>
    <span>{{relTime .Post.CreatedAt}}</span>
    {{if .Post.CommunitySlug}}<a href="/c/{{.Post.CommunitySlug}}" class="bg-crema border border-tinta px-1">#{{.Post.CommunityName}}</a>{{end}}
  </div>
  {{if eq .Post.Kind "long"}}
    <h3 class="font-bold text-lg mb-1"><a href="/posts/{{.Post.ID}}" class="hover:underline">{{.Post.Title}}</a></h3>
    <p class="text-sm whitespace-pre-wrap">{{preview .Post.Content 200}}</p>
    <a href="/posts/{{.Post.ID}}" class="font-mono text-xs text-naranja font-bold">leer más →</a>
  {{else}}
    <p class="whitespace-pre-wrap">{{.Post.Content}}</p>
  {{end}}
  <div class="flex items-center gap-4 mt-3">
    {{template "vote" dict "Post" .Post "CSRF" .CSRF "Me" (not (eq .User nil))}}
    <a href="/posts/{{.Post.ID}}#comments" class="font-mono text-xs text-tinta/70">comentarios ({{num .Post.CommentCount}})</a>
  </div>
</article>
{{end}}
```

`web/templates/partials/feed_items.html` (usado en página completa y como respuesta HTMX):
```html
{{define "feed_items"}}
{{range .Posts}}
  {{template "post_card" dict "Post" . "CSRF" $.CSRF "User" $.User}}
{{else}}
  <p class="font-mono text-sm border-2 border-dashed border-tinta bg-white p-6 text-center">nada por aquí... {{if .User}}publicá algo o seguí a alguien{{else}}<a href="/register" class="underline">registrate</a> para empezar{{end}}</p>
{{end}}
{{if .HasMore}}
<div id="load-more">
  <button class="w-full border-2 border-tinta bg-white py-2 font-mono text-sm hover:bg-damasco"
    hx-get="/?tab={{.Tab}}&cursor={{.Cursor}}" hx-target="#load-more" hx-swap="outerHTML">cargar más ↓</button>
</div>
{{end}}
{{end}}
```

`web/templates/partials/composer.html`:
```html
{{define "composer"}}
<form method="post" action="/posts" class="border-2 border-tinta bg-white p-4 mb-6">
  <input type="hidden" name="csrf" value="{{.CSRF}}">
  <div class="flex items-center gap-4 font-mono text-sm mb-3">
    <input type="radio" name="kind" value="short" id="k-short" checked class="sr-only">
    <label for="k-short" class="border-2 border-tinta px-2 py-1 cursor-pointer">corto</label>
    <input type="radio" name="kind" value="long" id="k-long" class="peer sr-only">
    <label for="k-long" class="border-2 border-tinta px-2 py-1 cursor-pointer">largo</label>
  </div>
  <div class="hidden peer-checked:block space-y-2 mb-3">
    <input name="title" maxlength="120" placeholder="título" class="w-full border-2 border-tinta px-2 py-1 font-bold">
    <select name="community_id" class="border-2 border-tinta px-2 py-1 bg-white font-mono text-sm">
      <option value="">sin comunidad</option>
      {{range .Communities}}<option value="{{.ID}}">#{{.Name}}</option>{{end}}
    </select>
  </div>
  <textarea name="content" rows="3" maxlength="10000" placeholder="¿qué estás pensando?" class="w-full border-2 border-tinta px-2 py-1 mb-2"></textarea>
  {{if .PostErr}}<p class="font-mono text-xs text-naranja mb-2">{{.PostErr}}</p>{{end}}
  <div class="flex justify-between items-center font-mono text-xs">
    <span>corto: 300 / largo: 10.000 caracteres</span>
    <button class="border-2 border-tinta bg-damasco px-4 py-1 font-bold hover:bg-naranja hover:text-white">publicar</button>
  </div>
</form>
{{end}}
```

`web/templates/partials/comment.html`:
```html
{{define "comment"}}
<article class="border-2 border-tinta bg-white p-4 mb-3">
  <div class="flex items-center gap-2 font-mono text-xs text-tinta/70 mb-1">
    <img src="{{avatar .AuthorUsername}}" alt="" width="16" height="16" class="border border-tinta">
    <a href="/u/{{.AuthorUsername}}" class="font-bold text-tinta">@{{.AuthorUsername}}</a>
    <span>·</span><span>{{relTime .CreatedAt}}</span>
  </div>
  <p class="text-sm whitespace-pre-wrap">{{.Content}}</p>
</article>
{{end}}
```

`web/templates/partials/follow_button.html`:
```html
{{define "follow_button"}}
<div id="follow-{{.Username}}">
{{if .IsSelf}}
  <span class="font-mono text-xs border-2 border-tinta px-2 py-1">sos vos</span>
{{else if .Me}}
  <button hx-post="/users/{{.Username}}/follow" hx-target="#follow-{{.Username}}" hx-swap="outerHTML"
    class="border-2 border-tinta px-3 py-1 font-mono text-sm {{if .Following}}bg-white{{else}}bg-damasco font-bold{{end}}">
    {{if .Following}}✓ siguiendo{{else}}+ seguir{{end}}
  </button>
{{end}}
</div>
{{end}}
```

- [ ] **Step 6: Escribir páginas (content blocks)**

`web/templates/index.html`:
```html
{{define "content"}}
<div class="grid md:grid-cols-3 gap-6">
  <div class="md:col-span-2 space-y-6">
    {{if .User}}{{template "composer" .}}{{end}}
    <nav class="font-mono text-sm flex border-2 border-tinta bg-white">
      <a href="/?tab=recientes" class="flex-1 px-3 py-2 text-center {{if eq .Tab "recientes"}}bg-tinta text-white{{end}}">recientes</a>
      <a href="/?tab=populares" class="flex-1 px-3 py-2 text-center {{if eq .Tab "populares"}}bg-tinta text-white{{end}}">populares</a>
      <a href="/?tab=siguiendo" class="flex-1 px-3 py-2 text-center {{if eq .Tab "siguiendo"}}bg-tinta text-white{{end}}">siguiendo</a>
    </nav>
    <div id="feed">
      {{template "feed_items" .}}
    </div>
  </div>
  <aside class="space-y-6">
    <div class="border-2 border-tinta bg-white p-4 font-mono text-sm">
      <h2 class="font-bold mb-2">comunidades</h2>
      <ul class="space-y-1">
        {{range .Communities}}<li><a href="/c/{{.Slug}}" class="block px-2 py-1 hover:bg-crema">#{{.Name}}</a></li>{{end}}
      </ul>
    </div>
    <div class="border-2 border-tinta bg-white p-4 font-mono text-xs text-tinta/70">
      <p>cdc es una comunidad retro: posts cortos, posts largos, puntos y comunidades. Sin algoritmos, sin ruido.</p>
    </div>
  </aside>
</div>
{{end}}
```

`web/templates/login.html`:
```html
{{define "content"}}
<div class="max-w-sm mx-auto">
  <h1 class="font-mono font-bold text-xl mb-4">ingresar</h1>
  <form method="post" action="/login" class="border-2 border-tinta bg-white p-4 space-y-3">
    {{if .Error}}<p class="font-mono text-xs text-naranja">{{.Error}}</p>{{end}}
    <input name="username" placeholder="usuario" autocomplete="username" class="w-full border-2 border-tinta px-2 py-1">
    <input name="password" type="password" placeholder="contraseña" autocomplete="current-password" class="w-full border-2 border-tinta px-2 py-1">
    <button class="w-full border-2 border-tinta bg-damasco py-1 font-mono font-bold hover:bg-naranja hover:text-white">entrar</button>
  </form>
  <p class="font-mono text-xs mt-3 text-tinta/70">¿No tenés cuenta? <a href="/register" class="underline">registrate</a></p>
</div>
{{end}}
```

`web/templates/register.html`: análogo con `username`, `password`, `password2` (confirmación), placeholder demo (demo1234 para los usuarios demo) y texto "ya tenés cuenta? ingresá".

`web/templates/post.html`:
```html
{{define "content"}}
<article class="border-2 border-tinta bg-white p-6 mb-6">
  <div class="flex items-center gap-2 font-mono text-xs text-tinta/70 mb-3">
    <img src="{{avatar .Post.AuthorUsername}}" alt="" width="24" height="24" class="border border-tinta">
    <a href="/u/{{.Post.AuthorUsername}}" class="font-bold text-tinta">@{{.Post.AuthorUsername}}</a>
    <span>·</span><span>{{relTime .Post.CreatedAt}}</span>
    {{if .Post.CommunitySlug}}<a href="/c/{{.Post.CommunitySlug}}" class="bg-crema border border-tinta px-1">#{{.Post.CommunityName}}</a>{{end}}
  </div>
  {{if eq .Post.Kind "long"}}<h1 class="text-2xl font-bold mb-3">{{.Post.Title}}</h1>{{end}}
  <div class="whitespace-pre-wrap">{{.Post.Content}}</div>
  <div class="mt-4">
    {{template "vote" dict "Post" .Post "CSRF" .CSRF "Me" (not (eq .User nil))}}
  </div>
</article>
<section id="comments">
  <h2 class="font-mono font-bold mb-3">comentarios ({{num .CommentCount}})</h2>
  {{if .User}}
  <form method="post" action="/posts/{{.Post.ID}}/comments" class="border-2 border-tinta bg-white p-4 mb-4">
    <input type="hidden" name="csrf" value="{{.CSRF}}">
    <textarea name="content" rows="3" maxlength="1000" placeholder="dejá tu comentario" class="w-full border-2 border-tinta px-2 py-1 mb-2"></textarea>
    <div class="flex justify-between items-center font-mono text-xs">
      <span>máx 1.000 caracteres</span>
      <button class="border-2 border-tinta bg-damasco px-4 py-1 font-bold hover:bg-naranja hover:text-white">comentar</button>
    </div>
  </form>
  {{else}}
  <p class="font-mono text-sm border-2 border-dashed border-tinta bg-white p-4 mb-4"><a href="/login" class="underline">ingresá</a> para comentar</p>
  {{end}}
  {{range .Comments}}{{template "comment" .}}{{end}}
</section>
{{end}}
```

`web/templates/profile.html`:
```html
{{define "content"}}
<div class="border-2 border-tinta bg-white p-6 mb-6">
  <div class="flex items-start justify-between">
    <div class="flex items-center gap-4">
      <img src="{{avatar .Profile.Username}}" alt="" width="64" height="64" class="border-2 border-tinta">
      <div>
        <h1 class="font-mono font-bold text-xl">@{{.Profile.Username}}</h1>
        {{if .Profile.Bio}}<p class="text-sm mt-1">{{.Profile.Bio}}</p>{{end}}
        <p class="font-mono text-xs text-tinta/70 mt-2">posts: {{num .Stats.Posts}} · seguidores: {{num .Stats.Followers}} · siguiendo: {{num .Stats.Following}}</p>
      </div>
    </div>
    {{template "follow_button" dict "Username" .Profile.Username "Me" (not (eq .User nil)) "IsSelf" .IsSelf "Following" .Following}}
  </div>
</div>
<div id="feed">
  {{range .Posts}}
    {{template "post_card" dict "Post" . "CSRF" $.CSRF "User" $.User}}
  {{else}}
    <p class="font-mono text-sm border-2 border-dashed border-tinta bg-white p-6 text-center">no publicó nada todavía.</p>
  {{end}}
</div>
{{end}}
```

`web/templates/community.html`:
```html
{{define "content"}}
<div class="border-2 border-tinta bg-white p-6 mb-6">
  <h1 class="font-mono font-bold text-xl">#{{.Community.Name}}</h1>
  {{if .Community.Description}}<p class="text-sm mt-1">{{.Community.Description}}</p>{{end}}
  <p class="font-mono text-xs text-tinta/70 mt-2">posts: {{num .Total}}</p>
</div>
<div id="feed">
  {{template "feed_items" .}}
</div>
{{end}}
```

- [ ] **Step 7: Commit**

```bash
git add web/ Makefile .gitignore && git commit -m "feat: base visual retro con Tailwind y templates"
```

---

### Task 5: Handlers de autenticación (con tests)

**Files:**
- Create: `internal/config/config.go`
- Create: `internal/http/server.go`, `internal/http/render.go`, `internal/http/middleware.go`
- Create: `internal/http/handlers_auth.go`
- Create: `cmd/server/main.go`
- Test: `internal/http/auth_handlers_test.go` + helpers `internal/http/testutil_test.go`

**Interfaces:**
- Consumes: `db.Open`, `db.Seed`, `auth.*`, `web.Templates`/`web.Static`, modelos.
- Produces:
  - `config.Config{Port string; DBPath string; Secret []byte}` + `config.Load()`
  - `http.Server` (tipo con `db *gorm.DB`, `tmpl *template.Template`, `secret []byte`)
  - `http.NewServer(gdb *gorm.DB, secret []byte) *Server`
  - `(s *Server) ServeHTTP(w, r)` (implementa `http.Handler`)
  - `(s *Server) render(w, r, name string, data any, status int)`
  - `(s *Server) renderPartial(w, r, name string, data any, status int)` (con header `HX-Request` no se usa, solo existe para claridad)
  - `ctxUser(r) *models.User` (helper del paquete)
  - Rutas: `GET/POST /login`, `GET/POST /register`, `POST /logout`
  - `Page{Title string; User *models.User; CSRF string}` (base de datos de vista)

- [ ] **Step 1: Escribir los tests que fallan**

```go
// internal/http/testutil_test.go
package http_test

import (
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"regexp"
	"testing"

	"gorm.io/gorm"

	"cdc/internal/db"
	"cdc/internal/http"
)

var testSecret = []byte("test-secret")

func newTestServer(t *testing.T) (*http.Server, *gorm.DB) {
	t.Helper()
	gdb := db.OpenTest(t)
	return http.NewServer(gdb, testSecret), gdb
}

func newClient(t *testing.T, s *http.Server) (*http.Client, *httptest.Server) {
	t.Helper()
	ts := httptest.NewServer(s)
	t.Cleanup(ts.Close)
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	return &http.Client{Jar: jar}, ts
}

var csrfRe = regexp.MustCompile(`name="csrf" content="([^"]+)"`)

func getCSRF(t *testing.T, body string) string {
	t.Helper()
	m := csrfRe.FindStringSubmatch(body)
	if m == nil {
		t.Fatal("no se encontró el token csrf en el body")
	}
	return m[1]
}

func form(vals map[string]string) *http.Request {
	req, _ := http.NewRequest("POST", "/", nil)
	q := req.URL.Query()
	for k, v := range vals {
		q.Add(k, v)
	}
	return req
}
```

```go
// internal/http/auth_handlers_test.go
package http_test

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"gorm.io/gorm"

	"cdc/internal/db"
	"cdc/internal/models"
)

func mustRegister(t *testing.T, c *http.Client, ts string, token, user, pass string) {
	t.Helper()
	vals := url.Values{"username": {user}, "password": {pass}, "password2": {pass}, "csrf": {token}}
	res, err := c.PostForm(ts+"/register", vals)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusSeeOther {
		body, _ := io.ReadAll(res.Body)
		t.Fatalf("register: status %d, body: %s", res.StatusCode, body)
	}
}

func TestRegisterLoginLogout(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)

	// página de registro expone el layout con csrf
	res, err := c.Get(ts + "/register")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	token := getCSRF(t, string(body))

	mustRegister(t, c, ts, token, "tester", "clave12345")

	var u models.User
	if err := gdb.Where("username = ?", "tester").First(&u).Error; err != nil {
		t.Fatalf("usuario no creado: %v", err)
	}

	// sesión seteada → home muestra @tester
	res, err = c.Get(ts + "/")
	if err != nil {
		t.Fatal(err)
	}
	home, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if !strings.Contains(string(home), "@tester") {
		t.Fatal("el home no muestra el usuario logueado")
	}

	// logout
	vals := url.Values{"csrf": {getCSRF(t, string(home))}}
	res, err = c.PostForm(ts+"/logout", vals)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	res, err = c.Get(ts + "/")
	if err != nil {
		t.Fatal(err)
	}
	home2, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if strings.Contains(string(home2), "@tester") {
		t.Fatal("después del logout el usuario sigue logueado")
	}
}

func TestRegisterValidation(t *testing.T) {
	s, _ := newTestServer(t)
	c, ts := newClient(t, s)

	res, _ := c.Get(ts + "/register")
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	token := getCSRF(t, string(body))

	cases := []struct{ user, pass string }{
		{"ab", "clave12345"},                    // corto
		{"nombre con espacios", "clave12345"},   // inválido
		{"tester!", "clave12345"},               // símbolo
		{"tester", "corta"},                     // password corta
		{"Tester", "clave12345"},                // mayúsculas → se normaliza, debería pasar
		{"tester", "clave12345"},                // duplicado
	}
	for i, tc := range cases {
		vals := url.Values{"username": {tc.user}, "password": {tc.pass}, "password2": {tc.pass}, "csrf": {token}}
		res, err := c.PostForm(ts+"/register", vals)
		if err != nil {
			t.Fatal(err)
		}
		body, _ := io.ReadAll(res.Body)
		res.Body.Close()
		status := res.StatusCode
		lowerUser := strings.ToLower(tc.user)
		if i == 4 { // mayúsculas normalizadas: registro OK
			if status != http.StatusSeeOther {
				t.Errorf("caso %d (%s): se esperaba redirect, status %d", i, tc.user, status)
			}
			continue
		}
		if i == 5 { // duplicado → error de nuevo
			if status != http.StatusUnprocessableEntity && status != http.StatusOK {
				t.Errorf("caso %d (%s): se esperaba error, status %d", i, tc.user, status)
			}
			continue
		}
		if status != http.StatusUnprocessableEntity {
			t.Errorf("caso %d (%q): se esperaba 422, status %d, body: %s", i, tc.user, status, body)
		}
		_ = lowerUser
	}
}

func TestLoginWrongPassword(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	gdb.Create(&models.User{Username: "admin", PasswordHash: mustHash(t, "correcta"), CreatedAt: models.Now()})

	res, _ := c.Get(ts + "/login")
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	token := getCSRF(t, string(body))

	vals := url.Values{"username": {"admin"}, "password": {"incorrecta"}}
	res, err := c.PostForm(ts+"/login", vals)
	if err != nil {
		t.Fatal(err)
	}
	body, _ = io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != http.StatusUnprocessableEntity || !strings.Contains(string(body), "contraseña") {
		t.Fatalf("login con password mala debería fallar con mensaje; status=%d", res.StatusCode)
	}
}

func mustHash(t *testing.T, pw string) string {
	t.Helper()
	h, err := authHash(pw)
	if err != nil {
		t.Fatal(err)
	}
	return h
}
```

> Nota: en `auth_handlers_test.go` agregar `import "cdc/internal/auth"` y definir `authHash = auth.HashPassword`.

- [ ] **Step 2: Correr los tests para verlos fallar**
  Run: `go test ./internal/http/`
  Expected: FAIL (no compila).

- [ ] **Step 3: Escribir `internal/config/config.go`**

```go
package config

import (
	"log"
	"os"
)

type Config struct {
	Port   string
	DBPath string
	Secret []byte
}

func Load() Config {
	port := envOr("CDC_PORT", "8080")
	dbPath := envOr("CDC_DB_PATH", "data/cdc.db")
	secret := os.Getenv("CDC_SECRET")
	if secret == "" {
		log.Println("AVISO: CDC_SECRET no está definido; usando secreto de desarrollo")
		secret = "dev-only-secret-cambiar-en-produccion"
	}
	return Config{Port: port, DBPath: dbPath, Secret: []byte(secret)}
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
```

- [ ] **Step 4: Escribir `internal/http/render.go`**

```go
package http

import (
	"errors"
	"fmt"
	"html/template"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"cdc/internal/auth"
	"cdc/internal/models"
	"cdc/web"
)

type Page struct {
	Title string
	User  *models.User
	CSRF  string
}

func newTemplate() (*template.Template, error) {
	funcs := template.FuncMap{
		"relTime": relTime,
		"num":     num,
		"avatar":  func(u string) string { return "/avatars/" + u + ".svg" },
		"preview": preview,
		"dict":    dict,
	}
	return template.New("cdc").Funcs(funcs).ParseFS(web.Templates, "templates/*.html", "templates/partials/*.html")
}

func (s *Server) page(w http.ResponseWriter, r *http.Request, title string) Page {
	return Page{Title: title, User: ctxUser(r), CSRF: auth.CSRFToken(s.secret, currentUserID(r))}
}

func (s *Server) render(w http.ResponseWriter, r *http.Request, name string, data any, status int) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if err := s.tmpl.ExecuteTemplate(w, name, data); err != nil {
		http.Error(w, "error al renderizar", http.StatusInternalServerError)
	}
}

func (s *Server) renderPartial(w http.ResponseWriter, r *http.Request, name string, data any, status int) {
	s.render(w, r, name, data, status)
}

func currentUserID(r *http.Request) uint {
	if u := ctxUser(r); u != nil {
		return u.ID
	}
	return 0
}

func relTime(unix int64) string {
	d := time.Since(time.Unix(unix, 0))
	switch {
	case d < time.Minute:
		return "ahora"
	case d < time.Hour:
		return fmt.Sprintf("hace %d min", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("hace %d h", int(d.Hours()))
	case d < 30*24*time.Hour:
		return fmt.Sprintf("hace %d d", int(d.Hours()/24))
	default:
		return time.Unix(unix, 0).Format("02/01/2006")
	}
}

func num(n int64) string {
	neg := n < 0
	if neg {
		n = -n
	}
	s := strconv.FormatInt(n, 10)
	parts := make([]string, 0, len(s)/3+1)
	for len(s) > 3 {
		parts = append([]string{s[len(s)-3:]}, parts...)
		s = s[:len(s)-3]
	}
	parts = append([]string{s}, parts...)
	out := strings.Join(parts, ".")
	if neg {
		return "-" + out
	}
	return out
}

func preview(s string, n int) string {
	runes := []rune(s)
	if len(runes) <= n {
		return s
	}
	return string(runes[:n]) + "…"
}

func dict(values ...any) (map[string]any, error) {
	if len(values)%2 != 0 {
		return nil, errors.New("dict: cantidad impar de argumentos")
	}
	m := make(map[string]any, len(values)/2)
	for i := 0; i < len(values); i += 2 {
		m[values[i].(string)] = values[i+1]
	}
	return m, nil
}

var _ = math.MaxInt64 // reservado
```

- [ ] **Step 5: Escribir `internal/http/server.go`**

```go
package http

import (
	"context"
	"html/template"
	"net/http"

	"gorm.io/gorm"

	"cdc/internal/auth"
	"cdc/internal/models"
)

type ctxKey int

const ctxKeyUser ctxKey = iota

type Server struct {
	db     *gorm.DB
	tmpl   *template.Template
	secret []byte
	mux    *http.ServeMux
}

func NewServer(gdb *gorm.DB, secret []byte) *Server {
	tmpl, err := newTemplate()
	if err != nil {
		panic(err)
	}
	s := &Server{db: gdb, tmpl: tmpl, secret: secret}
	mux := http.NewServeMux()

	mux.HandleFunc("GET /", s.handleFeed)
	mux.HandleFunc("GET /login", s.handleLoginForm)
	mux.HandleFunc("POST /login", s.handleLogin)
	mux.HandleFunc("GET /register", s.handleRegisterForm)
	mux.HandleFunc("POST /register", s.handleRegister)
	mux.HandleFunc("POST /logout", s.handleLogout)
	mux.HandleFunc("POST /posts", s.handlePublish)
	mux.HandleFunc("GET /posts/{id}", s.handlePostDetail)
	mux.HandleFunc("POST /posts/{id}/vote", s.handleVote)
	mux.HandleFunc("POST /posts/{id}/comments", s.handleComment)
	mux.HandleFunc("GET /users/{username}", s.handleProfile)
	mux.HandleFunc("POST /users/{username}/follow", s.handleFollow)
	mux.HandleFunc("GET /c/{slug}", s.handleCommunity)
	mux.HandleFunc("GET /avatars/{username}", s.handleAvatar)
	mux.Handle("GET /static/", s.staticHandler())

	s.mux = mux
	return s
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mux.ServeHTTP(w, r)
}

func ctxUser(r *http.Request) *models.User {
	u, _ := r.Context().Value(ctxKeyUser).(*models.User)
	return u
}

var _ = context.Background
var _ = auth.CookieName
```

- [ ] **Step 6: Escribir `internal/http/middleware.go`**

```go
package http

import (
	"compress/gzip"
	"context"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"cdc/internal/auth"
	"cdc/internal/models"
	"cdc/web"
)

func (s *Server) withMiddleware(next http.Handler) http.Handler {
	return s.withSession(s.withCSRF(s.withGzip(s.withRecover(logger(next)))))
}
```

> Nota: el árbol de middleware se aplica dentro de `NewServer` (ver server.go): el handler final es `s.withMiddleware(s.mux)` y `ServeHTTP` delega. Ajustar server.go en consecuencia:

```go
// en NewServer, reemplazar s.mux = mux por:
s.mux = mux
s.handler = s.withMiddleware(mux)
// y ServeHTTP: s.handler.ServeHTTP(w, r)
```

```go
func logger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s %s", r.Method, r.URL.Path, time.Since(start))
	})
}

func (s *Server) withRecover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				log.Printf("panic: %v", rec)
				http.Error(w, "error interno", http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func (s *Server) withSession(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var user *models.User
		if c, err := r.Cookie(auth.CookieName); err == nil {
			if sess, ok := auth.VerifySession(s.secret, c.Value); ok {
				var u models.User
				if err := s.db.First(&u, sess.UserID).Error; err == nil {
					user = &u
				}
			}
		}
		ctx := context.WithValue(r.Context(), ctxKeyUser, user)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (s *Server) withCSRF(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			if user := ctxUser(r); user != nil {
				token := r.FormValue("csrf")
				if token == "" {
					token = r.Header.Get("X-CSRF-Token")
				}
				if !auth.ValidCSRF(s.secret, user.ID, token) {
					http.Error(w, "csrf inválido", http.StatusForbidden)
					return
				}
			}
		}
		next.ServeHTTP(w, r)
	})
}

type gzipWriter struct {
	http.ResponseWriter
	zw *gzip.Writer
}

func (g *gzipWriter) Write(b []byte) (int, error) { return g.zw.Write(b) }

func (g *gzipWriter) WriteHeader(code int) {
	g.Header().Del("Content-Length")
	g.ResponseWriter.WriteHeader(code)
}

func (g *gzipWriter) Flush() {
	g.zw.Flush()
	if f, ok := g.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

func (s *Server) withGzip(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
			next.ServeHTTP(w, r)
			return
		}
		w.Header().Set("Content-Encoding", "gzip")
		w.Header().Add("Vary", "Accept-Encoding")
		zw := gzip.NewWriter(w)
		defer zw.Close()
		gw := &gzipWriter{ResponseWriter: w, zw: zw}
		next.ServeHTTP(gw, r)
	})
}

func (s *Server) staticHandler() http.Handler {
	h := http.StripPrefix("/static/", http.FileServer(http.FS(web.Static)))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "public, max-age=86400")
		h.ServeHTTP(w, r)
	})
}

var _ io.Reader // reservado
```

- [ ] **Step 7: Escribir `internal/http/handlers_auth.go`**

```go
package http

import (
	"log"
	"net/http"
	"regexp"
	"strings"
	"time"

	"golang.org/x/crypto/argon2" // solo para referencia; se usa auth.HashPassword
	"gorm.io/gorm"

	"cdc/internal/auth"
	"cdc/internal/models"
)

var usernameRe = regexp.MustCompile(`^[a-z0-9_]{3,20}$`)

func (s *Server) handleLoginForm(w http.ResponseWriter, r *http.Request) {
	s.render(w, r, "web/templates/login.html", s.page(w, r, "ingresar"), http.StatusOK)
}
```

> Nota: los templates se parsean por nombre de archivo dentro del FS, así que los `define` (`layout`, `content`) son los nombres ejecutables. `s.render(w, r, "layout", data, status)` siempre ejecuta `layout` (que incluye `content`); las páginas de error usan la misma vía. Ajustar en render.go:

```go
func (s *Server) render(w http.ResponseWriter, r *http.Request, _ string, data any, status int) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if err := s.tmpl.ExecuteTemplate(w, "layout", data); err != nil {
		http.Error(w, "error al renderizar", http.StatusInternalServerError)
	}
}
```

```go
func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	username := strings.ToLower(strings.TrimSpace(r.FormValue("username")))
	password := r.FormValue("password")
	var u models.User
	err := s.db.Where("username = ?", username).First(&u).Error
	if err != nil || !auth.VerifyPassword(u.PasswordHash, password) {
		p := s.page(w, r, "ingresar")
		p.Title = "ingresar"
		s.render(w, r, "login", map[string]any{"Page": p, "Error": "usuario o contraseña incorrectos"}, http.StatusUnprocessableEntity)
		return
	}
	s.setSession(w, u.ID)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (s *Server) handleRegisterForm(w http.ResponseWriter, r *http.Request) {
	s.render(w, r, "register", s.page(w, r, "registrarse"), http.StatusOK)
}

func (s *Server) handleRegister(w http.ResponseWriter, r *http.Request) {
	username := strings.ToLower(strings.TrimSpace(r.FormValue("username")))
	password := r.FormValue("password")
	password2 := r.FormValue("password2")
	page := s.page(w, r, "registrarse")
	perr := validateRegister(username, password, password2, s.db)
	if perr != "" {
		s.render(w, r, "register", map[string]any{"Page": page, "Error": perr}, http.StatusUnprocessableEntity)
		return
	}
	hash, err := auth.HashPassword(password)
	if err != nil {
		http.Error(w, "error interno", http.StatusInternalServerError)
		return
	}
	u := models.User{Username: username, PasswordHash: hash, CreatedAt: models.Now()}
	if err := s.db.Create(&u).Error; err != nil {
		msg := "no se pudo crear el usuario"
		if strings.Contains(err.Error(), "UNIQUE") {
			msg = "ese usuario ya existe"
		}
		s.render(w, r, "register", map[string]any{"Page": page, "Error": msg}, http.StatusUnprocessableEntity)
		return
	}
	log.Printf("usuario registrado: %s", username)
	s.setSession(w, u.ID)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name: auth.CookieName, Value: "", Path: "/",
		HttpOnly: true, SameSite: http.SameSiteLaxMode, MaxAge: -1,
	})
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (s *Server) setSession(w http.ResponseWriter, userID uint) {
	token, err := auth.SignSession(s.secret, userID, auth.SessionTTL)
	if err != nil {
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name: auth.CookieName, Value: token, Path: "/",
		HttpOnly: true, SameSite: http.SameSiteLaxMode,
		MaxAge: int(auth.SessionTTL.Seconds()),
	})
}

func validateRegister(username, password, password2 string, gdb *gorm.DB) string {
	if !usernameRe.MatchString(username) {
		return "el usuario debe tener 3-20 caracteres: minúsculas, números y _"
	}
	if len(password) < 8 {
		return "la contraseña debe tener al menos 8 caracteres"
	}
	if password != password2 {
		return "las contraseñas no coinciden"
	}
	var count int64
	gdb.Model(&models.User{}).Where("username = ?", username).Count(&count)
	if count > 0 {
		return "ese usuario ya existe"
	}
	return ""
}

var _ = time.Now
var _ = argon2.IDKey // referencia para evitar import sin uso si se quita algo
```

- [ ] **Step 8: Escribir `cmd/server/main.go`**

```go
package main

import (
	"log"
	"net/http"

	"cdc/internal/config"
	"cdc/internal/db"
	"cdc/internal/http"
)

func main() {
	cfg := config.Load()
	gdb, err := db.Open(cfg.DBPath, false)
	if err != nil {
		log.Fatalf("base de datos: %v", err)
	}
	if err := db.Seed(gdb); err != nil {
		log.Fatalf("seed: %v", err)
	}
	addr := ":" + cfg.Port
	log.Printf("cdc escuchando en http://localhost%s", addr)
	if err := http.ListenAndServe(addr, http.NewServer(gdb, cfg.Secret)); err != nil {
		log.Fatal(err)
	}
}
```

- [ ] **Step 9: Corregir `NewServer` para aplicar middleware y verificar**

Ajustar `server.go`: agregar campo `handler http.Handler`; al final de `NewServer`:
```go
s.handler = s.withMiddleware(mux)
```
y `ServeHTTP` → `s.handler.ServeHTTP(w, r)`. Además `handleFeed` debe existir (stub que renderiza index con datos vacíos) para que compile; se completa en la Task 6.

- [ ] **Step 10: Correr tests y arrancar el servidor**

Run: `go test ./internal/... -v` y `make build && ./cdc &` luego `curl -s localhost:8080/ | head -5`
Expected: PASS; el home devuelve HTML del layout.

- [ ] **Step 11: Commit**

```bash
git add internal/ cmd/ && git commit -m "feat: handlers de autenticación con middleware"
```

---

### Task 6: Feed con 3 pestañas y paginación por cursor (con tests)

**Files:**
- Create: `internal/http/feed.go` (query + enrich)
- Create: `internal/http/handlers_feed.go`
- Test: `internal/http/feed_test.go`

**Interfaces:**
- Consumes: `Page`, `render`, `ctxUser`, modelos, `db`.
- Produces:
  - `type FeedPost struct { models.Post; AuthorUsername, CommunitySlug, CommunityName string; CommentCount int64; MyVote int }`
  - `type FeedData struct { Page; Tab string; Posts []FeedPost; Cursor string; HasMore bool; Communities []models.Community; PostErr string }`
  - `(s *Server) feedQuery(tab string, cursor string, uid uint) ([]models.Post, string, bool, error)` — devuelve posts (≤ LIMIT+1), próximo cursor, hasMore.
  - `(s *Server) enrich(posts []models.Post, uid uint) []FeedPost`
  - `GET /` (tab: recientes|populares|siguiendo; respuesta HTMX = partial `feed_items`)

- [ ] **Step 1: Escribir los tests que fallan**

```go
// internal/http/feed_test.go
package http_test

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"gorm.io/gorm"

	"cdc/internal/models"
)

func seedUser(t *testing.T, gdb *gorm.DB, username string) uint {
	t.Helper()
	u := models.User{Username: username, PasswordHash: "x", CreatedAt: models.Now()}
	if err := gdb.Create(&u).Error; err != nil {
		t.Fatal(err)
	}
	return u.ID
}

func seedPost(t *testing.T, gdb *gorm.DB, author uint, kind, title, content string, agoHours int, points int) uint {
	t.Helper()
	p := models.Post{
		AuthorID: author, Kind: kind, Title: title, Content: content,
		Points: points, CreatedAt: models.Now() - int64(agoHours)*3600,
	}
	if err := gdb.Create(&p).Error; err != nil {
		t.Fatal(err)
	}
	return p.ID
}

func TestFeedRecientesOrderAndPagination(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	au := seedUser(t, gdb, "autor")

	// 22 posts escalonados: el id más alto es el más reciente
	for i := 0; i < 22; i++ {
		seedPost(t, gdb, au, "short", "", fmt.Sprintf("post %02d", i), 22-i, 0)
	}

	res, err := c.Get(ts + "/?tab=recientes")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	page1 := string(body)

	if !strings.Contains(page1, "post 21") || strings.Contains(page1, "post 00") {
		t.Fatal("la primera página debería empezar por el más reciente (post 21) y no contener el más viejo")
	}
	if !strings.Contains(page1, "cargar más") {
		t.Fatal("con 22 posts debería haber botón de cargar más")
	}

	// extraer cursor del botón
	idx := strings.Index(page1, "cursor=")
	if idx < 0 {
		t.Fatal("no hay cursor en el botón")
	}
	cursor := page1[idx+len("cursor="):]
	cursor = cursor[:strings.Index(cursor, `"`)]
	if cursor == "" {
		t.Fatal("cursor vacío")
	}

	req, _ := http.NewRequest("GET", ts+"/?tab=recientes&cursor="+cursor, nil)
	req.Header.Set("HX-Request", "true")
	res, err = c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	body, _ = io.ReadAll(res.Body)
	res.Body.Close()
	page2 := string(body)

	if !strings.Contains(page2, "post 00") {
		t.Fatalf("la segunda página debería contener el post más viejo; body: %.200s", page2)
	}
	if strings.Contains(page2, "cargar más") {
		t.Fatal("después de 22 posts no debería haber más botón")
	}
	if strings.Contains(page2, "post 21") {
		t.Fatal("la segunda página no debería repetir posts")
	}
}

func TestFeedPopularesOrder(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	au := seedUser(t, gdb, "autor")
	seedPost(t, gdb, au, "short", "", "menos votado", 10, 1)
	seedPost(t, gdb, au, "short", "", "más votado", 11, 9)
	seedPost(t, gdb, au, "short", "", "medio", 12, 5)

	res, _ := c.Get(ts + "/?tab=populares")
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if strings.Index(string(body), "más votado") > strings.Index(string(body), "menos votado") {
		t.Fatal("populares debería ordenar por puntos desc")
	}
}

func TestFeedSiguiendoRequiresLogin(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	au := seedUser(t, gdb, "autor")
	seedPost(t, gdb, au, "short", "", "solo para seguidores", 1, 0)

	res, _ := c.Get(ts + "/?tab=siguiendo")
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if strings.Contains(string(body), "solo para seguidores") {
		t.Fatal("sin login, el tab siguiendo no debería mostrar posts")
	}
	if !strings.Contains(string(body), "registrate") {
		t.Fatal("sin login debería invitar a registrarse")
	}
}

func TestFeedSiguiendoMuestraSeguidos(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)

	// login como "visto"
	authHash := mustHash(t, "clave12345")
	gdb.Create(&models.User{Username: "visto", PasswordHash: authHash, CreatedAt: models.Now()})
	gdb.Create(&models.User{Username: "seguido", PasswordHash: "x", CreatedAt: models.Now()})
	gdb.Create(&models.User{Username: "ajeno", PasswordHash: "x", CreatedAt: models.Now()})

	res, _ := c.Get(ts + "/login")
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	token := getCSRF(t, string(body))
	vals := url.Values{"username": {"visto"}, "password": {"clave12345"}}
	c.PostForm(ts+"/login", vals)

	var u, seg, aje models.User
	gdb.Where("username = ?", "visto").First(&u)
	gdb.Where("username = ?", "seguido").First(&seg)
	gdb.Where("username = ?", "ajeno").First(&aje)
	gdb.Create(&models.Follow{FollowerID: u.ID, FolloweeID: seg.ID, CreatedAt: models.Now()})
	seedPost(t, gdb, seg.ID, "short", "", "del seguido", 2, 0)
	seedPost(t, gdb, aje.ID, "short", "", "del ajeno", 2, 0)

	res, _ = c.Get(ts + "/?tab=siguiendo")
	body, _ = io.ReadAll(res.Body)
	res.Body.Close()
	if !strings.Contains(string(body), "del seguido") {
		t.Fatal("siguiendo debería mostrar posts de seguidos")
	}
	if strings.Contains(string(body), "del ajeno") {
		t.Fatal("siguiendo no debería mostrar posts de no seguidos")
	}
	_ = token
}
```

- [ ] **Step 2: Correr los tests para verlos fallar**
  Run: `go test ./internal/http/ -run TestFeed`
  Expected: FAIL (handleFeed es stub).

- [ ] **Step 3: Escribir `internal/http/feed.go`**

```go
package http

import (
	"fmt"
	"strconv"
	"strings"

	"gorm.io/gorm"

	"cdc/internal/models"
)

const feedLimit = 20

type FeedPost struct {
	models.Post
	AuthorUsername string
	CommunitySlug  string
	CommunityName  string
	CommentCount   int64
	MyVote         int
}

type FeedData struct {
	Page
	Tab          string
	Posts        []FeedPost
	Cursor       string
	HasMore      bool
	Communities  []models.Community
	PostErr      string
}

// feedQuery devuelve una página de posts (hasta feedLimit+1), el cursor del
// próximo request y si hay más. tab ∈ {recientes, populares, siguiendo}.
func (s *Server) feedQuery(tab, cursor string, uid uint) ([]models.Post, string, bool, error) {
	q := s.db.Model(&models.Post{}).Limit(feedLimit + 1)
	var next string
	switch tab {
	case "populares":
		p, id := parsePopularCursor(cursor)
		q = q.Where("points < ? OR (points = ? AND id < ?)", p, p, id).
			Order("points DESC, id DESC")
	case "siguiendo":
		q = q.Joins("JOIN follows ON follows.followee_id = posts.author_id AND follows.follower_id = ?", uid).
			Where("posts.id < ?", parseID(cursor)).
			Order("posts.created_at DESC, posts.id DESC")
	default:
		tab = "recientes"
		q = q.Where("id < ?", parseID(cursor)).Order("created_at DESC, id DESC")
	}
	var posts []models.Post
	if err := q.Find(&posts).Error; err != nil {
		return nil, "", false, err
	}
	hasMore := len(posts) > feedLimit
	if hasMore {
		posts = posts[:feedLimit]
	}
	if len(posts) > 0 {
		last := posts[len(posts)-1]
		if tab == "populares" {
			next = fmt.Sprintf("%d-%d", last.Points, last.ID)
		} else {
			next = strconv.FormatUint(uint64(last.ID), 10)
		}
	}
	return posts, next, hasMore, nil
}

func parseID(cursor string) uint {
	id, _ := strconv.ParseUint(cursor, 10, 64)
	return uint(id)
}

func parsePopularCursor(cursor string) (int, uint) {
	parts := strings.SplitN(cursor, "-", 2)
	if len(parts) != 2 {
		return 1<<31 - 1, 1<<63 - 1 // inicio: puntos máximos
	}
	p, _ := strconv.Atoi(parts[0])
	id, _ := strconv.ParseUint(parts[1], 10, 64)
	return p, uint(id)
}

// enrich agrega autor, comunidad, contador de comentarios y mi voto.
func (s *Server) enrich(posts []models.Post, uid uint) []FeedPost {
	out := make([]FeedPost, 0, len(posts))
	if len(posts) == 0 {
		return out
	}
	authorIDs := make([]uint, 0, len(posts))
	commIDs := make([]uint, 0, len(posts))
	for _, p := range posts {
		authorIDs = append(authorIDs, p.AuthorID)
		if p.CommunityID != nil {
			commIDs = append(commIDs, *p.CommunityID)
		}
	}
	var authors []models.User
	s.db.Where("id IN ?", authorIDs).Find(&authors)
	authorByID := map[uint]models.User{}
	for _, a := range authors {
		authorByID[a.ID] = a
	}
	var comms []models.Community
	if len(commIDs) > 0 {
		s.db.Where("id IN ?", commIDs).Find(&comms)
	}
	commByID := map[uint]models.Community{}
	for _, c := range comms {
		commByID[c.ID] = c
	}
	var counts []struct {
		PostID uint
		Total  int64
	}
	s.db.Model(&models.Comment{}).Select("post_id, COUNT(*) AS total").
		Where("post_id IN ?", postIDs(posts)).Group("post_id").Scan(&counts)
	countByPost := map[uint]int64{}
	for _, c := range counts {
		countByPost[c.PostID] = c.Total
	}
	voteByPost := map[uint]int{}
	if uid != 0 {
		var votes []models.Vote
		s.db.Where("user_id = ? AND post_id IN ?", uid, postIDs(posts)).Find(&votes)
		for _, v := range votes {
			voteByPost[v.PostID] = v.Value
		}
	}
	for _, p := range posts {
		fp := FeedPost{Post: p, CommentCount: countByPost[p.ID], MyVote: voteByPost[p.ID]}
		if a, ok := authorByID[p.AuthorID]; ok {
			fp.AuthorUsername = a.Username
		}
		if p.CommunityID != nil {
			if c, ok := commByID[*p.CommunityID]; ok {
				fp.CommunitySlug = c.Slug
				fp.CommunityName = c.Name
			}
		}
		out = append(out, fp)
	}
	return out
}

func postIDs(posts []models.Post) []uint {
	ids := make([]uint, 0, len(posts))
	for _, p := range posts {
		ids = append(ids, p.ID)
	}
	return ids
}
```

- [ ] **Step 4: Escribir `internal/http/handlers_feed.go`**

```go
package http

import (
	"net/http"

	"cdc/internal/models"
)

func (s *Server) handleFeed(w http.ResponseWriter, r *http.Request) {
	tab := r.URL.Query().Get("tab")
	if tab != "populares" && tab != "siguiendo" && tab != "recientes" {
		tab = "recientes"
	}
	cursor := r.URL.Query().Get("cursor")
	uid := currentUserID(r)

	var posts []models.Post
	var next string
	var hasMore bool
	var err error
	if tab == "siguiendo" && uid == 0 {
		posts, next, hasMore = nil, "", false
	} else {
		posts, next, hasMore, err = s.feedQuery(tab, cursor, uid)
		if err != nil {
			http.Error(w, "error interno", http.StatusInternalServerError)
			return
		}
	}

	data := FeedData{
		Page:    s.page(w, r, "cdc — comunidad retro"),
		Tab:     tab,
		Posts:   s.enrich(posts, uid),
		Cursor:  next,
		HasMore: hasMore,
	}
	var comms []models.Community
	s.db.Order("name ASC").Limit(50).Find(&comms)
	data.Communities = comms

	if r.Header.Get("HX-Request") != "" {
		s.renderPartial(w, r, "feed_items", data, http.StatusOK)
		return
	}
	s.render(w, r, "index", data, http.StatusOK)
}
```

- [ ] **Step 5: Correr tests**
  Run: `go test ./internal/http/ -run TestFeed -v`
  Expected: PASS. Luego `go test ./internal/...` completo.

- [ ] **Step 6: Commit**

```bash
git add internal/http/ && git commit -m "feat: feed con tabs y paginación por cursor"
```

---

### Task 7: Publicar posts (con tests)

**Files:**
- Create: `internal/http/handlers_posts.go` (publish + detail stub)
- Test: `internal/http/posts_test.go`

**Interfaces:**
- Consumes: `FeedData`, `Page`, `enrich`, `auth`.
- Produces:
  - `POST /posts` — valida kind, longitud; corto → redirect `/`; largo → redirect `/posts/{id}`.
  - `handlePostDetail` — stub que se completa en Task 11.

- [ ] **Step 1: Escribir los tests que fallan**

```go
// internal/http/posts_test.go
package http_test

import (
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

func loginAs(t *testing.T, c *http.Client, ts, user, pass string) string {
	t.Helper()
	res, _ := c.Get(ts + "/login")
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	token := getCSRF(t, string(body))
	vals := url.Values{"username": {user}, "password": {pass}}
	res, err := c.PostForm(ts+"/login", vals)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	return token
}

func publishForm(c *http.Client, ts, token string, vals url.Values) (*http.Response, []byte) {
	vals["csrf"] = []string{token}
	res, err := c.PostForm(ts+"/posts", vals)
	if err != nil {
		return nil, nil
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	return res, body
}

func TestPublishShortPost(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	mustRegister(t, c, ts, mustLoginCSRF(t, c, ts), "autor", "clave12345")
	token := mustLoginCSRF(t, c, ts) // no-op helper: ver nota
	_ = token

	loginAs(t, c, ts, "autor", "clave12345")
	token = loginAs(t, c, ts, "autor", "clave12345")

	res, body := publishForm(c, ts, token, url.Values{
		"kind": {"short"}, "content": {"hola mundo corto"},
	})
	if res.StatusCode != http.StatusSeeOther || res.Header.Get("Location") != "/" {
		t.Fatalf("short: se esperaba 303 a /, status=%d loc=%q body=%.200s", res.StatusCode, res.Header.Get("Location"), body)
	}
}

func TestPublishLongPostRedirectsToDetail(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	gdb.Create(&usermodel(t, "autor2", "clave12345"))
	loginAs(t, c, ts, "autor2", "clave12345")
	token := loginAs(t, c, ts, "autor2", "clave12345")

	res, _ := publishForm(c, ts, token, url.Values{
		"kind": {"long"}, "title": {"Mi post largo"}, "content": strings.Repeat("a", 50),
	})
	if res.StatusCode != http.StatusSeeOther {
		t.Fatalf("long: se esperaba 303, status=%d", res.StatusCode)
	}
	loc := res.Header.Get("Location")
	if !strings.HasPrefix(loc, "/posts/") {
		t.Fatalf("long: se esperaba redirect a /posts/{id}, loc=%q", loc)
	}
}

func TestPublishValidation(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	gdb.Create(&usermodel(t, "autor3", "clave12345"))
	loginAs(t, c, ts, "autor3", "clave12345")
	token := loginAs(t, c, ts, "autor3", "clave12345")

	cases := []url.Values{
		{"kind": {"short"}, "content": {""}},                                   // vacío
		{"kind": {"short"}, "content": {strings.Repeat("x", 301)}},             // muy largo
		{"kind": {"long"}, "content": {strings.Repeat("x", 300)}},              // falta título
		{"kind": {"long"}, "title": {"t"}, "content": {strings.Repeat("x", 10001)}}, // muy largo
		{"kind": {"bogus"}, "content": {"x"}},                                  // kind inválido
	}
	for i, vals := range cases {
		res, body := publishForm(c, ts, token, vals)
		if res.StatusCode != http.StatusUnprocessableEntity {
			t.Errorf("caso %d: se esperaba 422, status=%d body=%.120s", i, res.StatusCode, body)
		}
	}
}

func TestPublishRequiresLogin(t *testing.T) {
	s, _ := newTestServer(t)
	c, ts := newClient(t, s)
	res, _ := publishForm(c, ts, "", url.Values{"kind": {"short"}, "content": {"x"}})
	if res.StatusCode != http.StatusUnauthorized {
		t.Fatalf("publicar sin login debería dar 401, status=%d", res.StatusCode)
	}
}

func mustLoginCSRF(t *testing.T, c *http.Client, ts string) string {
	t.Helper()
	res, _ := c.Get(ts + "/")
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	return getCSRF(t, string(body))
}
```

> Nota de test: `usermodel(t, user, pass)` devuelve un `models.User` ya hasheado. Corregir el helper en el test final:

```go
func usermodel(t *testing.T, user, pass string) *models.User {
	t.Helper()
	return &models.User{Username: user, PasswordHash: mustHash(t, pass), CreatedAt: models.Now()}
}
```

- [ ] **Step 2: Correr tests para verlos fallar**
  Run: `go test ./internal/http/ -run TestPublish`
  Expected: FAIL (ruta no existe / 404).

- [ ] **Step 3: Escribir `internal/http/handlers_posts.go`**

```go
package http

import (
	"net/http"
	"strconv"
	"strings"

	"cdc/internal/models"
)

const (
	maxShortLen  = 300
	maxTitleLen  = 120
	maxLongLen   = 10000
)

func (s *Server) handlePublish(w http.ResponseWriter, r *http.Request) {
	user := ctxUser(r)
	if user == nil {
		http.Error(w, "iniciá sesión", http.StatusUnauthorized)
		return
	}
	kind := r.FormValue("kind")
	content := strings.TrimSpace(r.FormValue("content"))
	title := strings.TrimSpace(r.FormValue("title"))

	var perr string
	switch kind {
	case "short":
		if content == "" {
			perr = "el post no puede estar vacío"
		} else if len([]rune(content)) > maxShortLen {
			perr = "el post corto supera los 300 caracteres"
		}
	case "long":
		if title == "" {
			perr = "el post largo necesita un título"
		} else if len([]rune(title)) > maxTitleLen {
			perr = "el título supera los 120 caracteres"
		} else if content == "" {
			perr = "el post no puede estar vacío"
		} else if len([]rune(content)) > maxLongLen {
			perr = "el post largo supera los 10.000 caracteres"
		}
	default:
		perr = "tipo de post inválido"
	}
	if perr != "" {
		s.renderFeedError(w, r, perr)
		return
	}

	post := models.Post{
		AuthorID: user.ID, Kind: kind, Title: title, Content: content,
		CreatedAt: models.Now(),
	}
	if kind == "long" {
		if cid := r.FormValue("community_id"); cid != "" {
			if id, err := strconv.ParseUint(cid, 10, 64); err == nil {
				var n int64
				s.db.Model(&models.Community{}).Where("id = ?", id).Count(&n)
				if n > 0 {
					c := uint(id)
					post.CommunityID = &c
				}
			}
		}
	}
	if err := s.db.Create(&post).Error; err != nil {
		http.Error(w, "error interno", http.StatusInternalServerError)
		return
	}
	if kind == "long" {
		http.Redirect(w, r, "/posts/"+strconv.FormatUint(uint64(post.ID), 10), http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (s *Server) renderFeedError(w http.ResponseWriter, r *http.Request, msg string) {
	uid := currentUserID(r)
	posts, next, hasMore, _ := s.feedQuery("recientes", "", uid)
	data := FeedData{
		Page:    s.page(w, r, "cdc — comunidad retro"),
		Tab:     "recientes",
		Posts:   s.enrich(posts, uid),
		Cursor:  next,
		HasMore: hasMore,
		PostErr: msg,
	}
	var comms []models.Community
	s.db.Order("name ASC").Limit(50).Find(&comms)
	data.Communities = comms
	s.render(w, r, "index", data, http.StatusUnprocessableEntity)
}

func (s *Server) handlePostDetail(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseUint(r.PathValue("id"), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	var post models.Post
	if err := s.db.First(&post, id).Error; err != nil {
		http.NotFound(w, r)
		return
	}
	fp := s.enrich([]models.Post{post}, currentUserID(r))[0]
	data := map[string]any{
		"Page":     s.page(w, r, postTitle(fp)),
		"Post":     fp,
		"Comments": []any{},
	}
	s.render(w, r, "post", data, http.StatusOK)
}

func postTitle(p FeedPost) string {
	if p.Kind == "long" && p.Title != "" {
		return p.Title
	}
	return "post de @" + p.AuthorUsername
}
```

- [ ] **Step 4: Correr tests**
  Run: `go test ./internal/http/ -run TestPublish -v`
  Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/http/ && git commit -m "feat: publicar posts cortos y largos con validación"
```

---

### Task 8: Votar (transacción + partial HTMX) (con tests)

**Files:**
- Create: `internal/http/handlers_vote.go`
- Test: `internal/http/vote_test.go`

**Interfaces:**
- Consumes: `Page`, `FeedPost`, `vote` partial, `enrich`.
- Produces: `POST /posts/{id}/vote?dir=up|down` → 401 sin sesión, 404 si no existe el post, partial `vote` con score/estado nuevo.

- [ ] **Step 1: Escribir los tests que fallan**

```go
// internal/http/vote_test.go
package http_test

import (
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"gorm.io/gorm"

	"cdc/internal/models"
)

func TestVoteUnauthenticated(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	au := seedUser(t, gdb, "autor")
	id := seedPost(t, gdb, au, "short", "", "votable", 1, 0)

	req, _ := http.NewRequest("POST", ts+"/posts/"+itoa(id)+"/vote?dir=up", nil)
	res, err := c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusUnauthorized {
		t.Fatalf("votar sin sesión debería dar 401, status=%d", res.StatusCode)
	}
}

func TestVoteToggleFlow(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	au := seedUser(t, gdb, "autor")
	id := seedPost(t, gdb, au, "short", "", "votable", 1, 0)

	hash := mustHash(t, "clave12345")
	gdb.Create(&models.User{Username: "votante", PasswordHash: hash, CreatedAt: models.Now()})
	loginAs(t, c, ts, "votante", "clave12345")
	token := loginAs(t, c, ts, "votante", "clave12345")

	post := func(dir string) (int, string) {
		vals := url.Values{"csrf": {token}}
		req, _ := http.NewRequest("POST", ts+"/posts/"+itoa(id)+"/vote?dir="+dir, strings.NewReader(vals.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("HX-Request", "true")
		res, err := c.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		body, _ := io.ReadAll(res.Body)
		res.Body.Close()
		return res.StatusCode, string(body)
	}

	// up: points 0 → 1
	st, body := post("up")
	if st != http.StatusOK || !strings.Contains(body, `id="vote-`) {
		t.Fatalf("voto up: status=%d body=%.200s", st, body)
	}
	var v models.Vote
	if err := gdb.Where("post_id = ? AND user_id = ?", id, mustUserID(t, gdb, "votante")).First(&v).Error; err != nil {
		t.Fatalf("voto no guardado: %v", err)
	}
	if v.Value != 1 {
		t.Fatalf("voto debería ser +1, es %d", v.Value)
	}
	var p models.Post
	gdb.First(&p, id)
	if p.Points != 1 {
		t.Fatalf("points debería ser 1, es %d", p.Points)
	}

	// up de nuevo: toggle off → 0
	post("up")
	gdb.First(&p, id)
	if p.Points != 0 {
		t.Fatalf("toggle up debería dejar 0, es %d", p.Points)
	}
	if err := gdb.Where("post_id = ? AND user_id = ?", id, mustUserID(t, gdb, "votante")).First(&models.Vote{}).Error; err == nil {
		t.Fatal("el voto debería haberse borrado")
	}

	// down: → -1
	post("down")
	gdb.First(&p, id)
	if p.Points != -1 {
		t.Fatalf("down debería dejar -1, es %d", p.Points)
	}
	// up tras down: → +1 (delta 2)
	post("up")
	gdb.First(&p, id)
	if p.Points != 1 {
		t.Fatalf("up tras down debería dejar 1, es %d", p.Points)
	}
}

func TestVoteInvalidDir(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	au := seedUser(t, gdb, "autor")
	id := seedPost(t, gdb, au, "short", "", "votable", 1, 0)
	gdb.Create(&models.User{Username: "votante2", PasswordHash: mustHash(t, "clave12345"), CreatedAt: models.Now()})
	loginAs(t, c, ts, "votante2", "clave12345")
	token := loginAs(t, c, ts, "votante2", "clave12345")

	req, _ := http.NewRequest("POST", ts+"/posts/"+itoa(id)+"/vote?dir=lateral", strings.NewReader(url.Values{"csrf": {token}}.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusBadRequest {
		t.Fatalf("dir inválida debería dar 400, status=%d", res.StatusCode)
	}
}

func itoa(n uint) string { return fmt.Sprintf("%d", n) }

func mustUserID(t *testing.T, gdb *gorm.DB, username string) uint {
	t.Helper()
	var u models.User
	if err := gdb.Where("username = ?", username).First(&u).Error; err != nil {
		t.Fatal(err)
	}
	return u.ID
}
```

- [ ] **Step 2: Correr tests para verlos fallar**
  Run: `go test ./internal/http/ -run TestVote`
  Expected: FAIL.

- [ ] **Step 3: Escribir `internal/http/handlers_vote.go`**

```go
package http

import (
	"errors"
	"net/http"
	"strconv"

	"gorm.io/gorm"

	"cdc/internal/models"
)

func (s *Server) handleVote(w http.ResponseWriter, r *http.Request) {
	user := ctxUser(r)
	if user == nil {
		http.Error(w, "iniciá sesión", http.StatusUnauthorized)
		return
	}
	id, err := strconv.ParseUint(r.PathValue("id"), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	var value int
	switch r.URL.Query().Get("dir") {
	case "up":
		value = 1
	case "down":
		value = -1
	default:
		http.Error(w, "dirección inválida", http.StatusBadRequest)
		return
	}
	postID := uint(id)

	err = s.db.Transaction(func(tx *gorm.DB) error {
		var v models.Vote
		err := tx.Where("post_id = ? AND user_id = ?", postID, user.ID).First(&v).Error
		switch {
		case errors.Is(err, gorm.ErrRecordNotFound):
			if e := tx.Create(&models.Vote{PostID: postID, UserID: user.ID, Value: value, CreatedAt: models.Now()}).Error; e != nil {
				return e
			}
			return tx.Model(&models.Post{}).Where("id = ?", postID).
				UpdateColumn("points", gorm.Expr("points + ?", value)).Error
		case err != nil:
			return err
		case v.Value == value:
			if e := tx.Delete(&v).Error; e != nil {
				return e
			}
			return tx.Model(&models.Post{}).Where("id = ?", postID).
				UpdateColumn("points", gorm.Expr("points - ?", value)).Error
		default:
			if e := tx.Model(&v).Update("value", value).Error; e != nil {
				return e
			}
			return tx.Model(&models.Post{}).Where("id = ?", postID).
				UpdateColumn("points", gorm.Expr("points + ?", 2*value)).Error
		}
	})
	if err != nil {
		http.Error(w, "error interno", http.StatusInternalServerError)
		return
	}

	var post models.Post
	if err := s.db.First(&post, postID).Error; err != nil {
		http.NotFound(w, r)
		return
	}
	fp := s.enrich([]models.Post{post}, user.ID)[0]
	data := map[string]any{
		"Post": fp,
		"CSRF": tokenOf(s.secret, user.ID),
		"Me":   true,
	}
	s.renderPartial(w, r, "vote", data, http.StatusOK)
}
```

> Nota: `tokenOf` es un alias local de `auth.CSRFToken` para no acoplar; definirlo en render.go:

```go
func tokenOf(secret []byte, uid uint) string { return auth.CSRFToken(secret, uid) }
```

- [ ] **Step 4: Correr tests**
  Run: `go test ./internal/http/ -run TestVote -v`
  Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/http/ && git commit -m "feat: votos atómicos con puntos denormalizados y partial HTMX"
```

---

### Task 9: Seguir usuarios (con tests)

**Files:**
- Create: `internal/http/handlers_follow.go`
- Test: `internal/http/follow_test.go`

**Interfaces:**
- Consumes: `Page`, partial `follow_button`, `auth`.
- Produces: `POST /users/{username}/follow` → 401 sin sesión, 404 si no existe el usuario, toggle en transacción, partial `follow_button`.

- [ ] **Step 1: Escribir los tests que fallan**

```go
// internal/http/follow_test.go
package http_test

import (
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"gorm.io/gorm"

	"cdc/internal/models"
)

func TestFollowToggle(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	gdb.Create(&models.User{Username: "seguidor", PasswordHash: mustHash(t, "clave12345"), CreatedAt: models.Now()})
	gdb.Create(&models.User{Username: "famoso", PasswordHash: "x", CreatedAt: models.Now()})
	loginAs(t, c, ts, "seguidor", "clave12345")
	token := loginAs(t, c, ts, "seguidor", "clave12345")

	post := func() (int, string) {
		req, _ := http.NewRequest("POST", ts+"/users/famoso/follow", strings.NewReader(url.Values{"csrf": {token}}.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		res, err := c.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		body, _ := io.ReadAll(res.Body)
		res.Body.Close()
		return res.StatusCode, string(body)
	}

	st, body := post()
	if st != http.StatusOK || !strings.Contains(body, "siguiendo") {
		t.Fatalf("primer follow: status=%d body=%.200s", st, body)
	}
	seguidor := mustUserID(t, gdb, "seguidor")
	famoso := mustUserID(t, gdb, "famoso")
	var f models.Follow
	if err := gdb.Where("follower_id = ? AND followee_id = ?", seguidor, famoso).First(&f).Error; err != nil {
		t.Fatalf("follow no guardado: %v", err)
	}

	st, body = post()
	if st != http.StatusOK || !strings.Contains(body, "seguir") {
		t.Fatalf("unfollow: status=%d body=%.200s", st, body)
	}
	if err := gdb.Where("follower_id = ? AND followee_id = ?", seguidor, famoso).First(&models.Follow{}).Error; err == nil {
		t.Fatal("el follow debería haberse borrado")
	}
}

func TestFollowSelfRejected(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	gdb.Create(&models.User{Username: "solo", PasswordHash: mustHash(t, "clave12345"), CreatedAt: models.Now()})
	loginAs(t, c, ts, "solo", "clave12345")
	token := loginAs(t, c, ts, "solo", "clave12345")

	req, _ := http.NewRequest("POST", ts+"/users/solo/follow", strings.NewReader(url.Values{"csrf": {token}}.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusBadRequest {
		t.Fatalf("seguirse a uno mismo debería dar 400, status=%d", res.StatusCode)
	}
}

func TestFollowUnknownUser(t *testing.T) {
	s, _ := newTestServer(t)
	c, ts := newClient(t, s)
	gdb := s.DB // nota: exponer DB en tests vía helper si hace falta
	_ = gdb
	loginAs(t, c, ts, "nadie", "clave12345") // falla, no importa
	// Crear usuario para poder loguear
}
```

> Nota: para `TestFollowUnknownUser` crear primero un usuario real y verificar 404 al seguir a `noexiste`.

- [ ] **Step 2: Correr tests para verlos fallar**
  Run: `go test ./internal/http/ -run TestFollow`
  Expected: FAIL.

- [ ] **Step 3: Escribir `internal/http/handlers_follow.go`**

```go
package http

import (
	"errors"
	"net/http"

	"gorm.io/gorm"

	"cdc/internal/models"
)

func (s *Server) handleFollow(w http.ResponseWriter, r *http.Request) {
	user := ctxUser(r)
	if user == nil {
		http.Error(w, "iniciá sesión", http.StatusUnauthorized)
		return
	}
	username := r.PathValue("username")
	var target models.User
	if err := s.db.Where("username = ?", username).First(&target).Error; err != nil {
		http.NotFound(w, r)
		return
	}
	if target.ID == user.ID {
		http.Error(w, "no te podés seguir a vos mismo", http.StatusBadRequest)
		return
	}

	following := true
	err := s.db.Transaction(func(tx *gorm.DB) error {
		var f models.Follow
		err := tx.Where("follower_id = ? AND followee_id = ?", user.ID, target.ID).First(&f).Error
		switch {
		case errors.Is(err, gorm.ErrRecordNotFound):
			return tx.Create(&models.Follow{FollowerID: user.ID, FolloweeID: target.ID, CreatedAt: models.Now()}).Error
		case err != nil:
			return err
		default:
			following = false
			return tx.Delete(&f).Error
		}
	})
	if err != nil {
		http.Error(w, "error interno", http.StatusInternalServerError)
		return
	}

	data := map[string]any{
		"Username":  target.Username,
		"Me":        true,
		"IsSelf":    false,
		"Following": following,
	}
	s.renderPartial(w, r, "follow_button", data, http.StatusOK)
}
```

- [ ] **Step 4: Correr tests**
  Run: `go test ./internal/http/ -run TestFollow -v`
  Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/http/ && git commit -m "feat: seguir/dejar de seguir con partial HTMX"
```

---

### Task 10: Perfil + identicons (con tests)

**Files:**
- Create: `internal/http/identicon.go`
- Create: `internal/http/handlers_profile.go`
- Create: `internal/http/handlers_avatar.go`
- Test: `internal/http/identicon_test.go`, `internal/http/profile_test.go`

**Interfaces:**
- Consumes: `enrich`, `FeedPost`, `Page`, `auth`.
- Produces:
  - `identiconSVG(name string) string` — SVG 50×50 determinístico.
  - `GET /avatars/{username}` — sirve el SVG con `Cache-Control: public, max-age=86400`.
  - `GET /users/{username}` — perfil con stats y últimos 20 posts.

- [ ] **Step 1: Escribir los tests que fallan**

```go
// internal/http/identicon_test.go
package http_test

import (
	"strings"
	"testing"

	"cdc/internal/http"
)

func TestIdenticonDeterministic(t *testing.T) {
	a := http.IdenticonSVG("tomi")
	b := http.IdenticonSVG("tomi")
	if a != b {
		t.Fatal("el identicon debe ser determinístico para el mismo nombre")
	}
}

func TestIdenticonDiffers(t *testing.T) {
	if http.IdenticonSVG("tomi") == http.IdenticonSVG("tomas") {
		t.Fatal("nombres distintos deberían dar identicons distintos")
	}
}

func TestIdenticonIsSVG(t *testing.T) {
	svg := http.IdenticonSVG("tomi")
	if !strings.HasPrefix(svg, "<svg") || !strings.Contains(svg, "rect") {
		t.Fatalf("no parece un svg: %.80s", svg)
	}
}
```

```go
// internal/http/profile_test.go
package http_test

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"cdc/internal/models"
)

func TestProfilePage(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	au := seedUser(t, gdb, "autor")
	seedPost(t, gdb, au, "short", "", "un post de perfil", 1, 0)

	res, err := c.Get(ts + "/users/autor")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("perfil: status=%d", res.StatusCode)
	}
	if !strings.Contains(string(body), "@autor") || !strings.Contains(string(body), "un post de perfil") {
		t.Fatal("el perfil debería mostrar el usuario y sus posts")
	}
	if !strings.Contains(string(body), "posts: 1") {
		t.Fatal("el perfil debería mostrar el contador de posts")
	}
}

func TestProfileUnknownUser(t *testing.T) {
	s, _ := newTestServer(t)
	c, ts := newClient(t, s)
	res, _ := c.Get(ts + "/users/noexiste")
	res.Body.Close()
	if res.StatusCode != http.StatusNotFound {
		t.Fatalf("usuario inexistente debería dar 404, status=%d", res.StatusCode)
	}
}

func TestAvatarEndpoint(t *testing.T) {
	s, _ := newTestServer(t)
	c, ts := newClient(t, s)
	res, err := c.Get(ts + "/avatars/tomi.svg")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("avatar: status=%d", res.StatusCode)
	}
	if !strings.HasPrefix(string(body), "<svg") {
		t.Fatal("el avatar debería ser un svg")
	}
	if cc := res.Header.Get("Cache-Control"); !strings.Contains(cc, "max-age") {
		t.Fatal("el avatar debería tener cache headers")
	}
}
```

- [ ] **Step 2: Correr tests para verlos fallar**
  Run: `go test ./internal/http/ -run 'TestIdenticon|TestProfile|TestAvatar'`
  Expected: FAIL.

- [ ] **Step 3: Escribir `internal/http/identicon.go`**

```go
package http

import (
	"crypto/sha256"
	"fmt"
	"strings"
)

const (
	bgColor   = "#FFF7EE"
	c1Color   = "#F4A259"
	c2Color   = "#E86A17"
	cellSize  = 10
	gridSize  = 5
)

// IdenticonSVG genera un avatar 5x5 simétrico y determinístico a partir del nombre.
func IdenticonSVG(name string) string {
	h := sha256.Sum256([]byte(strings.ToLower(name)))
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="50" height="50" viewBox="0 0 50 50" shape-rendering="crispEdges">`)
	fmt.Fprintf(&b, `<rect width="50" height="50" fill="%s"/>`, bgColor)
	for y := 0; y < gridSize; y++ {
		for x := 0; x < (gridSize+1)/2; x++ {
			if h[y*gridSize+x]%3 == 0 {
				continue
			}
			color := c1Color
			if (x+y)%2 == 1 {
				color = c2Color
			}
			for _, mx := range []int{x, gridSize - 1 - x} {
				fmt.Fprintf(&b, `<rect x="%d" y="%d" width="%d" height="%d" fill="%s"/>`,
					mx*cellSize, y*cellSize, cellSize, cellSize, color)
			}
		}
	}
	b.WriteString(`</svg>`)
	return b.String()
}
```

- [ ] **Step 4: Escribir `internal/http/handlers_avatar.go`**

```go
package http

import (
	"io"
	"net/http"
	"strings"
)

func (s *Server) handleAvatar(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimSuffix(r.PathValue("username"), ".svg")
	w.Header().Set("Content-Type", "image/svg+xml")
	w.Header().Set("Cache-Control", "public, max-age=86400")
	io.WriteString(w, IdenticonSVG(name))
}
```

- [ ] **Step 5: Escribir `internal/http/handlers_profile.go`**

```go
package http

import (
	"net/http"

	"cdc/internal/models"
)

type ProfileData struct {
	Page
	Profile   *models.User
	Stats     struct{ Posts, Followers, Following int64 }
	Posts     []FeedPost
	IsSelf    bool
	Following bool
}

func (s *Server) handleProfile(w http.ResponseWriter, r *http.Request) {
	username := r.PathValue("username")
	var u models.User
	if err := s.db.Where("username = ?", username).First(&u).Error; err != nil {
		http.NotFound(w, r)
		return
	}
	data := ProfileData{Page: s.page(w, r, "@"+u.Username), Profile: &u}

	s.db.Model(&models.Post{}).Where("author_id = ?", u.ID).Count(&data.Stats.Posts)
	s.db.Model(&models.Follow{}).Where("followee_id = ?", u.ID).Count(&data.Stats.Followers)
	s.db.Model(&models.Follow{}).Where("follower_id = ?", u.ID).Count(&data.Stats.Following)

	var posts []models.Post
	s.db.Where("author_id = ?", u.ID).Order("created_at DESC, id DESC").Limit(20).Find(&posts)
	data.Posts = s.enrich(posts, currentUserID(r))

	me := ctxUser(r)
	if me != nil {
		data.IsSelf = me.ID == u.ID
		if !data.IsSelf {
			var n int64
			s.db.Model(&models.Follow{}).
				Where("follower_id = ? AND followee_id = ?", me.ID, u.ID).Count(&n)
			data.Following = n > 0
		}
	}
	s.render(w, r, "profile", data, http.StatusOK)
}
```

- [ ] **Step 6: Correr tests**
  Run: `go test ./internal/http/ -run 'TestIdenticon|TestProfile|TestAvatar' -v`
  Expected: PASS.

- [ ] **Step 7: Commit**

```bash
git add internal/http/ && git commit -m "feat: perfiles con stats y avatares identicon SVG"
```

---

### Task 11: Comunidades, detalle de post y comentarios (con tests)

**Files:**
- Create: `internal/http/handlers_community.go`, `internal/http/handlers_comments.go`
- Modify: `internal/http/handlers_posts.go` (detalle completo con comentarios)
- Test: `internal/http/community_test.go`, `internal/http/comments_test.go`

**Interfaces:**
- Consumes: `FeedData`, `enrich`, `FeedPost`, `Page`, partials `comment`, `vote`, `post_card`, `feed_items`.
- Produces:
  - `GET /c/{slug}` — header + posts largos con cursor.
  - `GET /posts/{id}` — detalle con votos y comentarios.
  - `POST /posts/{id}/comments` — crea comentario (≤1000 runes), redirect 303 al post.

- [ ] **Step 1: Escribir los tests que fallan**

```go
// internal/http/community_test.go
package http_test

import (
	"io"
	"net/http"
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
	if res.StatusCode != http.StatusOK {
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
	if res.StatusCode != http.StatusNotFound {
		t.Fatalf("comunidad inexistente debería dar 404, status=%d", res.StatusCode)
	}
}
```

```go
// internal/http/comments_test.go
package http_test

import (
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"cdc/internal/models"
)

func TestCommentFlow(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	au := seedUser(t, gdb, "autor")
	id := seedPost(t, gdb, au, "short", "", "post con comentarios", 1, 0)
	gdb.Create(&models.User{Username: "comentarista", PasswordHash: mustHash(t, "clave12345"), CreatedAt: models.Now()})
	loginAs(t, c, ts, "comentarista", "clave12345")
	token := loginAs(t, c, ts, "comentarista", "clave12345")

	res, err := c.PostForm(ts+"/posts/"+itoa(id)+"/comments", url.Values{
		"content": {"primer comentario"}, "csrf": {token},
	})
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusSeeOther {
		t.Fatalf("comentar debería redirigir, status=%d", res.StatusCode)
	}

	res, _ = c.Get(ts + "/posts/" + itoa(id))
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if !strings.Contains(string(body), "primer comentario") {
		t.Fatal("el detalle debería mostrar el comentario")
	}
	if !strings.Contains(string(body), "comentarios (1)") {
		t.Fatal("el contador de comentarios debería ser 1")
	}
}

func TestCommentTooLong(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	au := seedUser(t, gdb, "autor")
	id := seedPost(t, gdb, au, "short", "", "post", 1, 0)
	gdb.Create(&models.User{Username: "comentarista2", PasswordHash: mustHash(t, "clave12345"), CreatedAt: models.Now()})
	loginAs(t, c, ts, "comentarista2", "clave12345")
	token := loginAs(t, c, ts, "comentarista2", "clave12345")

	vals := url.Values{"content": {strings.Repeat("x", 1001)}, "csrf": {token}}
	res, err := c.PostForm(ts+"/posts/"+itoa(id)+"/comments", vals)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("comentario largo debería dar 422, status=%d", res.StatusCode)
	}
}

func TestCommentRequiresLogin(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	au := seedUser(t, gdb, "autor")
	id := seedPost(t, gdb, au, "short", "", "post", 1, 0)
	res, err := c.PostForm(ts+"/posts/"+itoa(id)+"/comments", url.Values{"content": {"x"}})
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusUnauthorized {
		t.Fatalf("comentar sin login debería dar 401, status=%d", res.StatusCode)
	}
}
```

- [ ] **Step 2: Correr tests para verlos fallar**
  Run: `go test ./internal/http/ -run 'TestCommunity|TestComment'`
  Expected: FAIL.

- [ ] **Step 3: Escribir `internal/http/handlers_community.go`**

```go
package http

import (
	"net/http"
	"strconv"

	"cdc/internal/models"
)

type CommunityData struct {
	FeedData
	Community *models.Community
	Total     int64
}

func (s *Server) handleCommunity(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	var com models.Community
	if err := s.db.Where("slug = ?", slug).First(&com).Error; err != nil {
		http.NotFound(w, r)
		return
	}
	cursor := r.URL.Query().Get("cursor")
	uid := currentUserID(r)

	q := s.db.Model(&models.Post{}).
		Where("community_id = ? AND id < ?", com.ID, parseID(cursor)).
		Order("created_at DESC, id DESC").Limit(feedLimit + 1)
	var posts []models.Post
	if err := q.Find(&posts).Error; err != nil {
		http.Error(w, "error interno", http.StatusInternalServerError)
		return
	}
	hasMore := len(posts) > feedLimit
	if hasMore {
		posts = posts[:feedLimit]
	}
	next := ""
	if len(posts) > 0 {
		next = strconv.FormatUint(uint64(posts[len(posts)-1].ID), 10)
	}
	var total int64
	s.db.Model(&models.Post{}).Where("community_id = ?", com.ID).Count(&total)

	data := CommunityData{
		FeedData: FeedData{
			Page:    s.page(w, r, "#"+com.Name),
			Tab:     "recientes",
			Posts:   s.enrich(posts, uid),
			Cursor:  next,
			HasMore: hasMore,
		},
		Community: &com,
		Total:     total,
	}
	if r.Header.Get("HX-Request") != "" {
		s.renderPartial(w, r, "feed_items", data.FeedData, http.StatusOK)
		return
	}
	s.render(w, r, "community", data, http.StatusOK)
}
```

- [ ] **Step 4: Reescribir `handlePostDetail` en `handlers_posts.go`**

```go
type PostData struct {
	Page
	Post         FeedPost
	Comments     []CommentView
	CommentCount int64
}

type CommentView struct {
	models.Comment
	AuthorUsername string
}

func (s *Server) handlePostDetail(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseUint(r.PathValue("id"), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	var post models.Post
	if err := s.db.First(&post, id).Error; err != nil {
		http.NotFound(w, r)
		return
	}
	uid := currentUserID(r)
	fp := s.enrich([]models.Post{post}, uid)[0]

	var comments []models.Comment
	s.db.Where("post_id = ?", id).Order("created_at ASC, id ASC").Find(&comments)
	authorIDs := make([]uint, 0, len(comments))
	for _, cm := range comments {
		authorIDs = append(authorIDs, cm.AuthorID)
	}
	var authors []models.User
	if len(authorIDs) > 0 {
		s.db.Where("id IN ?", authorIDs).Find(&authors)
	}
	authorByID := map[uint]string{}
	for _, a := range authors {
		authorByID[a.ID] = a.Username
	}
	views := make([]CommentView, 0, len(comments))
	for _, cm := range comments {
		views = append(views, CommentView{Comment: cm, AuthorUsername: authorByID[cm.AuthorID]})
	}

	data := PostData{
		Page:         s.page(w, r, postTitle(fp)),
		Post:         fp,
		Comments:     views,
		CommentCount: fp.CommentCount,
	}
	s.render(w, r, "post", data, http.StatusOK)
}
```

- [ ] **Step 5: Escribir `internal/http/handlers_comments.go`**

```go
package http

import (
	"net/http"
	"strconv"
	"strings"

	"cdc/internal/models"
)

const maxCommentLen = 1000

func (s *Server) handleComment(w http.ResponseWriter, r *http.Request) {
	user := ctxUser(r)
	if user == nil {
		http.Error(w, "iniciá sesión", http.StatusUnauthorized)
		return
	}
	id, err := strconv.ParseUint(r.PathValue("id"), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	var post models.Post
	if err := s.db.First(&post, id).Error; err != nil {
		http.NotFound(w, r)
		return
	}
	content := strings.TrimSpace(r.FormValue("content"))
	if content == "" || len([]rune(content)) > maxCommentLen {
		http.Error(w, "comentario inválido", http.StatusUnprocessableEntity)
		return
	}
	cm := models.Comment{PostID: uint(id), AuthorID: user.ID, Content: content, CreatedAt: models.Now()}
	if err := s.db.Create(&cm).Error; err != nil {
		http.Error(w, "error interno", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/posts/"+strconv.FormatUint(id, 10)+"#comments", http.StatusSeeOther)
}
```

- [ ] **Step 6: Correr todos los tests**
  Run: `go test ./internal/... -v`
  Expected: PASS total.

- [ ] **Step 7: Commit**

```bash
git add internal/http/ && git commit -m "feat: comunidades, detalle de post y comentarios"
```

---

### Task 12: Optimización (gzip, cache, EXPLAIN QUERY PLAN) (con tests)

**Files:**
- Create: `internal/http/perf_test.go`

**Interfaces:**
- Consumes: todo lo anterior.
- Produces: verificación de que (a) gzip comprime respuestas HTML, (b) las queries del feed usan índices, (c) benchmark informativo de la página de inicio.

- [ ] **Step 1: Escribir los tests**

```go
// internal/http/perf_test.go
package http_test

import (
	"compress/gzip"
	"io"
	"net/http"
	"strings"
	"testing"

	"cdc/internal/db"
	"cdc/internal/http"
	"cdc/internal/models"
)

func TestGzipResponses(t *testing.T) {
	s, _ := newTestServer(t)
	c, ts := newClient(t, s)
	req, _ := http.NewRequest("GET", ts+"/", nil)
	req.Header.Set("Accept-Encoding", "gzip")
	res, err := c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.Header.Get("Content-Encoding") != "gzip" {
		t.Fatalf("se esperaba Content-Encoding: gzip, got %q", res.Header.Get("Content-Encoding"))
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

func TestFeedUsesIndexes(t *testing.T) {
	gdb := db.OpenTest(t)
	// EXPLAIN QUERY PLAN de la query de recientes
	var rows []string
	gdb.Raw(`EXPLAIN QUERY PLAN
		SELECT * FROM posts WHERE id < ? ORDER BY created_at DESC, id DESC LIMIT 21`, 100).Scan(&rows)
	if !strings.Contains(strings.Join(rows, " "), "idx_posts_created") {
		t.Fatalf("recientes debería usar idx_posts_created: %v", rows)
	}

	var rows2 []string
	gdb.Raw(`EXPLAIN QUERY PLAN
		SELECT * FROM posts WHERE points < ? OR (points = ? AND id < ?)
		ORDER BY points DESC, id DESC LIMIT 21`, 5, 5, 100).Scan(&rows2)
	if !strings.Contains(strings.Join(rows2, " "), "idx_posts_popular") {
		t.Fatalf("populares debería usar idx_posts_popular: %v", rows2)
	}

	var rows3 []string
	gdb.Raw(`EXPLAIN QUERY PLAN
		SELECT posts.* FROM posts
		JOIN follows ON follows.followee_id = posts.author_id AND follows.follower_id = ?
		WHERE posts.id < ? ORDER BY posts.created_at DESC, posts.id DESC LIMIT 21`, 1, 100).Scan(&rows3)
	if !strings.Contains(strings.Join(rows3, " "), "idx_follows_follower") {
		t.Fatalf("siguiendo debería usar idx_follows_follower: %v", rows3)
	}
}

func BenchmarkFeedPage(b *testing.B) {
	gdb := db.OpenTest(b)
	if err := db.Seed(gdb); err != nil {
		b.Fatal(err)
	}
	s := http.NewServer(gdb, testSecret)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req, _ := http.NewRequest("GET", "/", nil)
		w := &nopWriter{h: http.Header{}}
		s.ServeHTTP(w, req)
	}
}

type nopWriter struct {
	h http.Header
}

func (n *nopWriter) Header() http.Header        { return n.h }
func (n *nopWriter) Write(p []byte) (int, error) { return len(p), nil }
func (n *nopWriter) WriteHeader(int)             {}

var _ = models.Now // referencia
```

- [ ] **Step 2: Correr tests y benchmark**
  Run: `go test ./internal/http/ -run 'TestGzip|TestFeedUsesIndexes' -v` y `go test ./internal/http/ -bench FeedPage -benchmem`
  Expected: PASS; el benchmark informa ns/op y B/op (meta: feed < 1ms con seed).

- [ ] **Step 3: Commit**

```bash
git add internal/http/ && git commit -m "test: gzip, plan de queries con índices y benchmark del feed"
```

---

### Task 13: Documentación final

**Files:**
- Create: `README.md`, `docs/decisions.md`, `docs/architecture.md`, `docs/database.md`

**Interfaces:**
- Consumes: todo lo construido.
- Produces: documentación completa del proyecto (ADR, arquitectura, esquema BD, guía de uso).

- [ ] **Step 1: Escribir `README.md`**

Contenido: descripción, stack, requerimientos (Go ≥1.22, make, curl), setup (`brew install go`, `make build`), config (tabla de env vars `CDC_PORT`, `CDC_DB_PATH`, `CDC_SECRET`), run (`make run`), demo (usuarios seed `admin`/`demo1234`, etc.), tests (`make test`), estructura del repo, atajos (avatares, partials), límites (validaciones), v2 (roadmap breve).

- [ ] **Step 2: Escribir `docs/decisions.md`**

ADRs ADR-1..ADR-7 (stack Go stdlib; GORM+glebarez sin CGO; sesiones stateless; puntos denormalizados; AutoMigrate v1 → goose v2; redirect tras publicar; identicons SVG) con estado, contexto, decisión, consecuencias.

- [ ] **Step 3: Escribir `docs/architecture.md`**

Pipeline de request, layout de paquetes, modelo de interacción HTMX (4 endpoints), esquema de datos a alto nivel, seguridad (argon2, cookies, CSRF, autoescape), rendimiento (gzip, índices, cursor, cache), go:embed y binario único.

- [ ] **Step 4: Escribir `docs/database.md`**

DDL completo (6 tablas + 8 índices), PRAGMAs, transacción de voto, cursors (recientes/populares tupla/siguiendo), mantenimiento (`PRAGMA optimize`, VACUUM condicional, backup `VACUUM INTO`), política de migraciones.

- [ ] **Step 5: Verificación final**

Run:
```bash
make clean && make build
go vet ./...
go test ./... -count=1
./cdc &   # prueba manual
curl -sI localhost:8080/ | head -5
curl -s localhost:8080/ | wc -c
kill %1
```
Expected: build sin errores, vet limpio, tests PASS, home sirve HTML (con gzip si `curl --compressed`).

- [ ] **Step 6: Commit final**

```bash
git add -A && git commit -m "docs: arquitectura, base de datos, decisiones y README"
```
```