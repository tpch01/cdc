# Base de datos de cdc

SQLite embebido (driver pure Go `modernc.org/sqlite` vía GORM). Un solo archivo `data/cdc.db` (más WAL y SHM), con WAL mode y foreign keys habilitadas.

## 1. Configuración de conexión

Aplicadas en `internal/db/db.go`:

```sql
PRAGMA journal_mode = WAL;      -- lecturas concurrentes con escrituras
PRAGMA foreign_keys = ON;       -- integridad referencial
PRAGMA synchronous = NORMAL;    -- durabilidad correcta con WAL, sin fsync de más
PRAGMA busy_timeout = 5000;     -- espera en vez de SQLITE_BUSY
```

GORM: `MaxOpenConns(1)` — un solo escritor, WAL cubre las lecturas. Timestamps como **INTEGER unix** (`models.Now()`).

## 2. Esquema (DDL efectivo)

Generado por GORM AutoMigrate + CHECK constraints declaradas en los modelos + índices explícitos. Equivalente a:

```sql
CREATE TABLE users (
    id            INTEGER PRIMARY KEY AUTOINCREMENT,
    username      TEXT NOT NULL UNIQUE,          -- normalizado a minúsculas en app
    password_hash TEXT NOT NULL,                 -- argon2id$m=…,t=…,p=…$salt$hash
    bio           TEXT NOT NULL DEFAULT '',
    created_at    INTEGER NOT NULL
);

CREATE TABLE communities (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    slug        TEXT NOT NULL UNIQUE,
    name        TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    created_at  INTEGER NOT NULL
);

CREATE TABLE posts (
    id           INTEGER PRIMARY KEY AUTOINCREMENT,
    author_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    kind         TEXT NOT NULL CHECK (kind IN ('short','long')),
    title        TEXT,                            -- solo kind='long'
    content      TEXT NOT NULL,
    community_id INTEGER REFERENCES communities(id) ON DELETE SET NULL,
    points       INTEGER NOT NULL DEFAULT 0,      -- denormalizado (ADR-4)
    created_at   INTEGER NOT NULL
);

CREATE TABLE votes (
    post_id    INTEGER NOT NULL REFERENCES posts(id) ON DELETE CASCADE,
    user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    value      INTEGER NOT NULL CHECK (value IN (-1,1)),
    created_at INTEGER NOT NULL,
    PRIMARY KEY (post_id, user_id)                -- un voto por usuario por post
);

CREATE TABLE follows (
    follower_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    followee_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at  INTEGER NOT NULL,
    PRIMARY KEY (follower_id, followee_id),
    CHECK (follower_id <> followee_id)            -- no auto-seguirse
);

CREATE TABLE community_follows (
    user_id      INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    community_id INTEGER NOT NULL REFERENCES communities(id) ON DELETE CASCADE,
    created_at   INTEGER NOT NULL,
    PRIMARY KEY (user_id, community_id)           -- un follow por usuario por comunidad
);

CREATE TABLE comments (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    post_id    INTEGER NOT NULL REFERENCES posts(id) ON DELETE CASCADE,
    author_id  INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    content    TEXT NOT NULL CHECK (length(content) <= 1000),
    created_at INTEGER NOT NULL
);
```

Notas:

- `username` y `slug` se normalizan a minúsculas en la capa de aplicación (collation NOCASE no es necesaria así).
- `votes` con PK compuesta: votar dos veces = `INSERT OR REPLACE` a nivel de lógica de negocio (toggle).
- Los `ON DELETE CASCADE` hacen que borrar un usuario limpie sus posts/votos/follows/comentarios.

## 3. Índices

```sql
CREATE INDEX idx_posts_created ON posts(created_at DESC, id DESC);   -- feed "recientes", perfil, comunidad
CREATE INDEX idx_posts_popular ON posts(points DESC, id DESC);       -- feed "populares" (cursor tupla)
CREATE INDEX idx_posts_author  ON posts(author_id, created_at DESC); -- perfil de usuario
CREATE INDEX idx_posts_comm    ON posts(community_id, created_at DESC); -- página de comunidad
CREATE INDEX idx_votes_user    ON votes(user_id);                    -- "mis votos" / reversión
CREATE INDEX idx_follows_followee ON follows(followee_id);           -- contador de seguidores
CREATE INDEX idx_comments_post ON comments(post_id, created_at);     -- detalle de post
```

**Decisión documentada (ADR-8):** NO hay `idx_follows_follower`: la PK compuesta `(follower_id, followee_id)` ya cubre las búsquedas por `follower_id` como covering index (verificado con EXPLAIN QUERY PLAN — el feed "siguiendo" usa `SEARCH follows USING COVERING INDEX sqlite_autoindex_follows_1`). Igual razonamiento aplica a `community_follows`: la PK `(user_id, community_id)` cubre "mis comunidades".

Los índices se crean con `CREATE INDEX IF NOT EXISTS` tras el AutoMigrate; el test `TestOpenMigratesAndIndexes` verifica que existan y `TestFeedUsesIndexes` que las queries del feed los usen.

## 4. Transacción crítica: el voto

`handleVote` (internal/http/handlers_vote.go) ejecuta en una única transacción GORM:

| Estado previo | Acción | Delta de puntos |
|---|---|---|
| Sin voto | `INSERT votes(value)` | `+value` |
| Voto igual (toggle off) | `DELETE votes` | `-value` |
| Voto opuesto (up→down) | `UPDATE votes SET value` | `2*value` (resta 2) |

En todos los casos: `UPDATE posts SET points = points + delta WHERE id = ?` en la misma transacción. **Consistencia garantizada:** nunca hay un voto sin su ajuste de puntos, ni viceversa.

## 5. Cursors de paginación

Sin `OFFSET`. `feedQuery` trae `LIMIT 21`, corta a 20 y devuelve `hasMore` + cursor:

- **Recientes / Siguiendo / Comunidad:** `cursor = id` del último post visible → `WHERE id < ? ORDER BY created_at DESC, id DESC`.
- **Populares:** cursor tupla `"points-id"` → `WHERE points < ? OR (points = ? AND id < ?) ORDER BY points DESC, id DESC`. El `id` desempata puntajes iguales, así el cursor es estable aunque cambien los votos entre páginas.

## 6. Mantenimiento

- **`PRAGMA optimize`** al cierre del proceso (en la ruta de shutdown) o periódico — reúne estadísticas del planner.
- **VACUUM** solo si `PRAGMA freelist_count > 1000` páginas; con WAL casi nunca es necesario.
- **Backup en caliente:** `sqlite3 data/cdc.db "VACUUM INTO 'backup-$(date +%F).db'"` — consistente sin detener el servicio.
- **Integridad:** `PRAGMA integrity_check` periódico si se sospecha corrupción (discos, cortes de energía).

## 7. Migraciones

**Política (ADR-5):** v1 usa GORM AutoMigrate (crea tablas/columnas nuevas, **nunca borra ni altera** constraints existentes). Los CHECK constraints y los índices viven en el código fuente (`models.go` + `db.go`), no en archivos SQL duplicados.

Para v2 (cuando haya datos reales en producción):

1. Adoptar `goose` o `golang-migrate` con archivos SQL versionados y tabla `schema_migrations`.
2. Cada migración en su propia transacción, con `up` y `down` reales.
3. Patrón para cambios complejos: crear tabla nueva → copiar con transformación → `DROP` + `RENAME` (ver `docs/superpowers/plans/…` referencias).

## 8. Seed

`db.Seed` es idempotente (no-op si ya hay usuarios): 6 usuarios demo (contraseña `demo1234`), 4 comunidades, 15 posts mixtos, 14 votos, 4 follows y 4 comentarios. Al final **recalcula** `posts.points` desde la suma de votos para garantizar consistencia del dato denormalizado.