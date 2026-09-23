# Base de datos de cdc

SQLite embebido (driver pure Go `modernc.org/sqlite` vía GORM). Un solo archivo `data/cdc.db` (más WAL y SHM), con WAL mode y `foreign_keys` habilitado en cada conexión (todavía sin FK declaradas: la integridad la garantiza la aplicación, ADR-15).

## 1. Configuración de conexión

Aplicadas en `internal/db/db.go`:

```sql
PRAGMA journal_mode = WAL;      -- lecturas concurrentes con escrituras
PRAGMA foreign_keys = ON;       -- listo para cuando haya FK declaradas (ADR-15)
PRAGMA synchronous = NORMAL;    -- durabilidad correcta con WAL, sin fsync de más
PRAGMA busy_timeout = 5000;     -- espera en vez de SQLITE_BUSY
```

Los pragmas se aplican en `Open` y `foreign_keys(1)` viaja además en el DSN (`_pragma=…`), para que valga en cada conexión nueva del pool. GORM: `MaxOpenConns(1)` — un solo escritor, WAL cubre las lecturas. Timestamps como **INTEGER unix** (`models.Now()`).

## 2. Esquema (DDL efectivo)

Generado por GORM AutoMigrate + CHECK constraints declaradas en los modelos + índices explícitos. Los `REFERENCES` de este bloque describen el diseño previsto: AutoMigrate no emite FOREIGN KEY (los modelos no declaran relaciones), así que v1 garantiza la integridad en la aplicación (ADR-15). `PRAGMA foreign_keys=ON` viaja en el DSN, listo para cuando se declaren las constraints. Equivalente a:

```sql
CREATE TABLE users (
    id              INTEGER PRIMARY KEY AUTOINCREMENT,
    username        TEXT NOT NULL UNIQUE,        -- normalizado a minúsculas en app
    password_hash   TEXT NOT NULL,               -- argon2id$m=…,t=…,p=…$salt$hash
    bio             TEXT NOT NULL DEFAULT '',
    session_version INTEGER NOT NULL DEFAULT 0,  -- cerrar todas las sesiones al cambiarla (ADR-28)
    is_admin        BOOLEAN NOT NULL DEFAULT 0,  -- lo sincroniza CDC_ADMIN al arrancar (ADR-33)
    created_at      INTEGER NOT NULL
);

CREATE TABLE communities (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    slug        TEXT NOT NULL UNIQUE,
    name        TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    created_at  INTEGER NOT NULL
);

CREATE TABLE posts (
    id              INTEGER PRIMARY KEY AUTOINCREMENT,
    author_id       INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    kind            TEXT NOT NULL CHECK (kind IN ('short','long')),
    title           TEXT,                            -- solo kind='long'
    content         TEXT NOT NULL,
    community_id    INTEGER REFERENCES communities(id) ON DELETE SET NULL,
    points          INTEGER NOT NULL DEFAULT 0,      -- denormalizado (ADR-4)
    last_comment_at INTEGER NOT NULL DEFAULT 0,      -- bump del tab "activos" y comunidades
    created_at      INTEGER NOT NULL,
    edited_at       INTEGER                          -- última edición del autor (ADR-32)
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
    parent_id  INTEGER REFERENCES comments(id) ON DELETE CASCADE,  -- árbol de comentarios
    content    TEXT NOT NULL CHECK (length(content) <= 1000),
    points     INTEGER NOT NULL DEFAULT 0,        -- denormalizado (votos de comentario)
    created_at INTEGER NOT NULL
);

CREATE TABLE comment_votes (
    comment_id INTEGER NOT NULL REFERENCES comments(id) ON DELETE CASCADE,
    user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    value      INTEGER NOT NULL CHECK (value IN (-1,1)),
    created_at INTEGER NOT NULL,
    PRIMARY KEY (comment_id, user_id)             -- un voto por usuario por comentario
);

CREATE TABLE saved_posts (
    user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    post_id    INTEGER NOT NULL REFERENCES posts(id) ON DELETE CASCADE,
    created_at INTEGER NOT NULL,
    PRIMARY KEY (user_id, post_id)                -- guardado por usuario
);

CREATE TABLE hidden_posts (
    user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    post_id    INTEGER NOT NULL REFERENCES posts(id) ON DELETE CASCADE,
    created_at INTEGER NOT NULL,
    PRIMARY KEY (user_id, post_id)                -- oculto por usuario
);

CREATE TABLE blocks (
    blocker_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    blocked_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at INTEGER NOT NULL,
    PRIMARY KEY (blocker_id, blocked_id),         -- dirigido en la fila...
    CHECK (blocker_id <> blocked_id)              -- ...mutuo en el efecto (ADR-29)
);

CREATE TABLE messages (
    id         INTEGER PRIMARY KEY,
    from_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    to_id      INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    body       TEXT    NOT NULL,
    created_at INTEGER NOT NULL,
    read_at    INTEGER
);

CREATE TABLE notifications (
    id         INTEGER PRIMARY KEY,
    user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    actor_id   INTEGER NOT NULL,
    kind       TEXT    NOT NULL,                  -- post_vote|comment_vote|comment|reply|follow
    post_id    INTEGER,
    comment_id INTEGER,
    created_at INTEGER NOT NULL,
    read_at    INTEGER
);

CREATE TABLE community_visits (
    community_id INTEGER NOT NULL REFERENCES communities(id) ON DELETE CASCADE,
    day          TEXT    NOT NULL,                -- YYYY-MM-DD (hora local)
    visits       INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (community_id, day)               -- contador agregado, sin usuario
);

CREATE TABLE reports (
    id          INTEGER PRIMARY KEY,
    reporter_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    post_id     INTEGER REFERENCES posts(id) ON DELETE CASCADE,     -- uno de los dos
    comment_id  INTEGER REFERENCES comments(id) ON DELETE CASCADE,
    reason      TEXT    NOT NULL,                 -- motivo (≤ 200); "sin motivo" si vino vacío
    created_at  INTEGER NOT NULL,
    resolved_at INTEGER,                          -- acción de moderación (ADR-33)
    resolved_by INTEGER REFERENCES users(id)
);

CREATE TABLE user_prefs (
    user_id             INTEGER PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    notify_post_vote    INTEGER NOT NULL,         -- 0/1: avisos por tipo (ADR-27)
    notify_comment_vote INTEGER NOT NULL,
    notify_comment      INTEGER NOT NULL,
    notify_reply        INTEGER NOT NULL,
    notify_follow       INTEGER NOT NULL,
    who_can_message     TEXT NOT NULL CHECK (who_can_message IN ('todos','seguidos','nadie')),
    profile_noindex     INTEGER NOT NULL,         -- fuera del sitemap + meta robots
    hide_online         INTEGER NOT NULL          -- no contar en "online"
);
```

Notas:

- `username` y `slug` se normalizan a minúsculas en la capa de aplicación (collation NOCASE no es necesaria así). El slug de una comunidad se genera del nombre (sin acentos, `[a-z0-9-]`, ≤ 40) y ante colisión lleva sufijo `-2`, `-3`, … (ADR-18).
- `votes` y `comment_votes` con PK compuesta: votar dos veces = toggle a nivel de lógica de negocio.
- `users.last_seen` (no listado arriba por brevedad) guarda la última actividad; alimenta el contador de online con ventana de 5 minutos.
- Los `ON DELETE CASCADE` describen el diseño previsto; como AutoMigrate no emite FOREIGN KEY (ADR-15), el borrado de cuenta lo hace la aplicación en una transacción (`deleteAccount`): posts, comentarios (propios y los de sus posts), votos, comment votes, follows, guardados, ocultos, avisos y mensajes, ajustando antes los puntos denormalizados de posts y comentarios ajenos y recalculando `posts.last_comment_at` de los posts donde había comentado.
- `messages` guarda los privados; `markConversationRead` marca los entrantes al abrir la conversación y `ROW_NUMBER()` arma la bandeja con el último mensaje por interlocutor.
- `notifications` se crea en las transacciones de voto a favor, comentario y follow; los avisos de voto no se duplican al alternar el voto y se retiran al deshacerlo; `markNotificationsRead` marca todo al abrir la página y el badge del header cuenta las no leídas con el índice parcial.
- `community_visits` es un contador por día: `registerCommunityVisit` hace un UPSERT (`visits + 1`) en cada vista de `/c/{slug}` y `communityWeeklyVisits` suma los últimos 7 días. Nunca guarda quién visitó (ADR-22).
- `users.session_version` sube al cambiar la contraseña: las cookies firmadas con una versión vieja dejan de valer (ADR-28).
- `user_prefs` no lleva DEFAULT en las columnas: los defaults (todo activado, `who_can_message='todos'`, perfil indexable, presencia visible) viven en la aplicación (`defaultUserPrefs`) y rigen mientras no exista fila; el primer guardado desde `/settings` la crea con un upsert que actualiza solo las columnas de la sección guardada (avisos y privacidad no se pisan). `notify()` consulta la fila por PK dentro de la transacción del aviso (ADR-27). El borrado de cuenta la elimina junto con el resto.
- `blocks`: la PK `(blocker_id, blocked_id)` cubre "a quién bloqueé" (lista de `/settings`) y `idx_blocks_blocked` la dirección inversa, que es la que usan los filtros `visiblePosts`/`visibleComments`/`visibleUsers`. Bloquear borra follows y avisos entre ambos en la misma transacción (ADR-29); el borrado de cuenta también la limpia.
- `reports`: reportes de posts y comentarios para `/moderacion` (ADR-33). `resolved_at` nil = pendiente; los índices únicos parciales evitan que un usuario repita el reporte del mismo objeto, y el borrado del contenido (propio, de admin o desde la cola) limpia los reportes que lo referencian. El borrado de cuenta los elimina por `reporter_id`, `resolved_by` o contenido propio.
- `users.is_admin` lo sincroniza `db.SyncAdmins` en cada arranque con `CDC_ADMIN` (la lista es la fuente de verdad); el perfil y los posts no lo exponen en la UI más allá del link a moderación y los botones de borrado.

## 3. Índices

```sql
CREATE INDEX idx_posts_created ON posts(created_at DESC, id DESC);      -- feed "recientes", perfil
CREATE INDEX idx_posts_popular ON posts(points DESC, id DESC);          -- feed "destacados" y /popular
CREATE INDEX idx_posts_bump    ON posts(last_comment_at DESC, id DESC); -- feed "activos" y comunidades
CREATE INDEX idx_posts_author  ON posts(author_id, created_at DESC);    -- perfil de usuario
CREATE INDEX idx_posts_comm    ON posts(community_id, created_at DESC); -- página de comunidad
CREATE INDEX idx_posts_comm_bump ON posts(community_id, last_comment_at DESC, id DESC); -- comunidades (orden por bump)
CREATE INDEX idx_votes_user_created ON votes(user_id, created_at DESC, post_id, value); -- perfil: pestañas "votados ±" (covering)
CREATE INDEX idx_follows_followee ON follows(followee_id);              -- contador de seguidores
CREATE INDEX idx_comments_post ON comments(post_id, created_at);         -- árbol de comentarios
CREATE INDEX idx_comments_author ON comments(author_id, created_at DESC, id DESC); -- comentarios del perfil y su conteo
CREATE INDEX idx_saved_user ON saved_posts(user_id, created_at DESC);   -- pestaña guardados
CREATE INDEX idx_hidden_user ON hidden_posts(user_id, created_at DESC); -- pestaña ocultos y filtros
CREATE INDEX idx_blocks_blocked ON blocks(blocked_id, created_at DESC); -- "quién me bloqueó" (filtros de visibilidad y listado inverso)
CREATE INDEX idx_community_visits_day ON community_visits(day, community_id); -- popular semanal de /comunidades
CREATE INDEX idx_notifications_user ON notifications(user_id, created_at DESC, id DESC); -- listado de avisos
CREATE INDEX idx_notifications_unread ON notifications(user_id) WHERE read_at IS NULL; -- badge de no leídos
CREATE INDEX idx_messages_inbox ON messages(to_id, created_at DESC, id DESC); -- bandeja y no leídos
CREATE INDEX idx_messages_from ON messages(from_id, to_id, created_at DESC, id DESC); -- conversación
CREATE INDEX idx_messages_unread ON messages(to_id) WHERE read_at IS NULL; -- badge de no leídos
CREATE INDEX idx_reports_pending ON reports(created_at DESC, id DESC) WHERE resolved_at IS NULL; -- cola de moderación
CREATE UNIQUE INDEX idx_reports_post ON reports(reporter_id, post_id) WHERE post_id IS NOT NULL; -- un reporte por usuario
CREATE UNIQUE INDEX idx_reports_comment ON reports(reporter_id, comment_id) WHERE comment_id IS NOT NULL;
```

**Decisión documentada (ADR-8):** NO hay `idx_follows_follower`: la PK compuesta `(follower_id, followee_id)` ya cubre las búsquedas por `follower_id` como covering index (verificado con EXPLAIN QUERY PLAN — el feed "siguiendo" usa `SEARCH follows USING COVERING INDEX sqlite_autoindex_follows_1`). Igual razonamiento aplica a `community_follows`: la PK `(user_id, community_id)` cubre "mis comunidades".

El mismo criterio eliminó `idx_comment_votes_user`: las consultas por comentario (`comment_id = ? AND user_id = ?` y `user_id = ? AND comment_id IN (…)`) usan el autoindex de la PK `(comment_id, user_id)` como covering index, incluso con listas IN grandes (verificado con EXPLAIN). También se limpiaron `idx_votes_created` e `idx_saved_created` (quedaron sin consumidor tras ADR-21) y `idx_votes_user`, reemplazado por `idx_votes_user_created`, que cubre las pestañas "votados ±" (filtro por `user_id` + orden por `created_at`). `idx_community_follows_comm` cubre "miembros de una comunidad" y el `GROUP BY community_id` de `/comunidades`, que la PK `(user_id, community_id)` no alcanza. Todos con `DROP INDEX IF EXISTS` en el schema para limpiar bases ya creadas; `TestProfileVotesUsesIndex` verifica el plan de votados.

Los índices se crean con `CREATE INDEX IF NOT EXISTS` tras el AutoMigrate (y los redundantes se limpian con `DROP INDEX IF EXISTS`, como `idx_comment_votes_user`); el test `TestOpenMigratesAndIndexes` verifica que existan, `TestFeedBaseUsesIndexes` que las queries del feed los usen y `TestProfileCommentsUsesIndex` que el perfil no escanee `comments`.

## 4. Transacción crítica: el voto

`handleVote` y `handleCommentVote` (internal/server/votes.go y comment_votes.go) ejecutan en una única transacción GORM, compartiendo `voteDelta` y `toggleVote`:

| Estado previo | Acción | Delta de puntos |
|---|---|---|
| Sin voto | `INSERT …` | `+value` |
| Voto igual (toggle off) | `DELETE …` | `-value` |
| Voto opuesto (up→down) | `UPDATE … SET value` | `2*value` (resta 2) |

En todos los casos: `UPDATE posts/comments SET points = points + delta WHERE id = ?` en la misma transacción. **Consistencia garantizada:** nunca hay un voto sin su ajuste de puntos, ni viceversa. La respuesta HTMX arma la vista mínima (`voteView`) con los puntos leídos en la misma transacción, sin releer ni enriquecer la entidad. Al comentar también se actualiza `posts.last_comment_at` (bump) en la misma transacción.

## 4b. Guardados y ocultos

`handlePostSave` y `handlePostHide` (internal/server/saves.go) también usan transacciones con `toggleRow`: crean o borran la fila en `saved_posts`/`hidden_posts` (el create usa `ON CONFLICT DO NOTHING`, idempotente ante requests simultáneos). Ocultar además excluye el post de feeds, comunidades y búsqueda mediante `posts.id NOT IN (SELECT post_id FROM hidden_posts WHERE user_id = ?)`. El estado se resuelve por lote en `enrich`.

## 5. Paginación numerada

Decisión en **ADR-9**. `feedQuery` usa `LIMIT 20 OFFSET (pagina-1)*20` + `COUNT(*)` por tab; las comunidades hacen lo mismo filtrando por `community_id` y ordenando por `last_comment_at DESC`.

- **Recientes:** `ORDER BY created_at DESC, id DESC`.
- **Destacados:** `ORDER BY points DESC, id DESC`.
- **Activos:** `ORDER BY last_comment_at DESC, id DESC`.
- **Siguiendo:** `JOIN follows` + orden por fecha.

El pager arma `[1][2][3]…[N]` con una ventana de ±2 y extremos; una página fuera de rango responde 404.

## 6. Mantenimiento

- **`PRAGMA optimize`** al cierre del proceso: `db.Close` lo ejecuta antes de cerrar la conexión (ver `cmd/server/main.go`, shutdown por SIGINT/SIGTERM).
- **VACUUM** manual (no está automatizado) solo si `PRAGMA freelist_count > 1000` páginas; con WAL casi nunca es necesario.
- **Backup en caliente:** `sqlite3 data/cdc.db "VACUUM INTO 'backup-$(date +%F).db'"` — consistente sin detener el servicio.
- **Integridad:** `PRAGMA integrity_check` periódico si se sospecha corrupción (discos, cortes de energía).

## 7. Migraciones

**Política (ADR-5):** v1 usa GORM AutoMigrate (crea tablas/columnas nuevas, **nunca borra ni altera** constraints existentes). Los CHECK constraints y los índices viven en el código fuente (`models.go` + `db.go`), no en archivos SQL duplicados.

Para v2 (cuando haya datos reales en producción):

1. Adoptar `goose` o `golang-migrate` con archivos SQL versionados y tabla `schema_migrations`.
2. Cada migración en su propia transacción, con `up` y `down` reales.
3. Patrón para cambios complejos: crear tabla nueva → copiar con transformación → `DROP` + `RENAME`. El DDL previsto y las notas de cada tabla están en la sección 2 de este documento.

## 8. Seed

`db.Seed` solo corre con `CDC_DEV=1` (ADR-14) y es idempotente (no-op si ya hay usuarios): 6 usuarios demo (contraseña `demo1234`, con `last_seen` reciente), 4 comunidades, 15 posts mixtos (todos con comunidad, ADR-16), 14 votos, 4 follows de usuarios, 5 follows de comunidades, 4 guardados, 1 oculto, 1 bloqueo (dama→gato), 2 mensajes, 5 avisos, 1 fila de `user_prefs`, visitas de los últimos días, 5 comentarios (incluye uno anidado con quotelink) y 4 votos de comentarios. Al final **recalcula** `posts.points`, `comments.points` y `posts.last_comment_at` para garantizar consistencia de los datos denormalizados.
