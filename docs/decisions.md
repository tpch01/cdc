# Decisiones de arquitectura (ADRs)

Cada ADR registra: contexto, decisión y consecuencias. Estado: **aceptada** salvo que se indique.

---

## ADR-1: Go con net/http stdlib (sin chi/gin/echo)

**Estado:** aceptada

**Contexto:** Se quiere el backend más liviano posible, con pocas dependencias y un binario único.

**Decisión:** Usar el router `net/http.ServeMux` de la stdlib (Go 1.22+ soporta métodos y wildcards: `GET /posts/{id}`). Sin frameworks HTTP.

**Consecuencias:** Cero dependencias de routing; los patrones de ruta quedan declarados en `NewServer`. Si algún día se necesitan middlewares complejos del ecosistema (rate limiting avanzado, auth federada), se puede migrar a `chi` sin tocar handlers (solo el mux).

## ADR-2: GORM + driver `glebarez/sqlite` (pure Go, sin CGO)

**Estado:** aceptada

**Contexto:** ORM solicitado; el driver clásico `mattn/go-sqlite3` requiere CGO (compilador C, builds más frágiles y lentos).

**Decisión:** `gorm.io/gorm` con el dialector `github.com/glebarez/sqlite` (pure Go sobre `modernc.org/sqlite`).

**Consecuencias:** Builds portables sin toolchain de C (solo 3 dependencias directas: gorm, glebarez/sqlite, x/crypto). Rendimiento de pure-Go algo menor que CGO en benchmarks extremos, irrelevante para esta escala.

## ADR-3: Sesiones stateless (cookie firmada con HMAC)

**Estado:** aceptada

**Contexto:** Evitar tabla de sesiones, estado en servidor y round-trips extra a la BD.

**Decisión:** La cookie `cdc_session` contiene `{userID, expiración}` en base64, firmada con HMAC-SHA256 usando `CDC_SECRET`. Cookie `HttpOnly`, `SameSite=Lax`, TTL 30 días.

**Consecuencias:** Cero almacenamiento de sesiones; invalidar una sesión requiere rotar el secreto (aceptable para v1). El usuario se resuelve en cada request con un `SELECT` por PK (cubierto por `PRAGMA` e índice de PK). Alternativa futura: sesiones en BD si se necesita revocación selectiva.

## ADR-4: Puntos denormalizados en `posts.points`

**Estado:** aceptada

**Contexto:** El feed "populares" ordena por puntos; calcular la suma de votos por query sería O(n) por post.

**Decisión:** `posts.points` se mantiene denormalizado y se actualiza **en la misma transacción** que inserta/borra/actualiza el voto (`INSERT OR REPLACE` en `votes` + `UPDATE posts SET points = points + delta`).

**Consecuencias:** Ordenar por puntos es O(1) con `idx_posts_popular`. La consistencia está garantizada por la transacción GORM; el seed recalcula los puntos al final como red de seguridad. Si se quiere historial completo de puntos, v2 con tabla de auditoría.

## ADR-5: Migraciones: AutoMigrate en v1, SQL versionadas en v2

**Estado:** aceptada

**Contexto:** Necesidad de evolucionar el esquema sin perder datos.

**Decisión:** v1 usa GORM AutoMigrate (solo crea tablas/columnas nuevas, nunca borra) + `CREATE INDEX IF NOT EXISTS` explícitos. Política documentada: cuando haya esquemas en producción, migrar a migraciones SQL versionadas (goose/golang-migrate) con tabla `schema_migrations`, cada migración en una transacción con `up`/`down`.

**Consecuencias:** Setup mínimo para v1; los CHECK constraints y los índices están declarados en el código (`models` + `db.go`), no hay archivos SQL duplicados que se desincronicen.

## ADR-6: Publicar post → redirect 303 (sin HTMX)

**Estado:** aceptada

**Contexto:** Reducir superficie de interacciones HTMX al mínimo.

**Decisión:** Crear posts con POST de formulario normal; respuesta 303: a `/` para cortos, a `/posts/{id}` para largos. El swap OOB de HTMX queda para v2.

**Consecuencias:** Correcto por defecto (PRG: Post/Redirect/Get, sin re-envíos al refrescar), funciona sin JavaScript, y el feed no necesita reconciliar estado parcial.

## ADR-7: Avatares identicon SVG generados por username

**Estado:** aceptada

**Contexto:** Evitar almacenamiento de imágenes, uploads y procesamiento de archivos.

**Decisión:** `GET /avatars/{username}.svg` genera un SVG 5×5 simétrico determinístico (SHA-256 del username → bits → celdas en paleta damasco) con `Cache-Control: public, max-age=86400`.

**Consecuencias:** Cero bytes de imágenes almacenados; el mismo usuario siempre tiene el mismo avatar; el SVG se genera en ~microsegundos. Los identicons no cambian si el username es estable.

## ADR-8: Índices — el PK compuesto cubre `follows.follower_id`

**Estado:** aceptada

**Contexto:** Durante la verificación con EXPLAIN QUERY PLAN, el optimizador eligió el índice del PK compuesto `(follower_id, followee_id)` como covering index para el feed "siguiendo".

**Decisión:** Se eliminó `idx_follows_follower` por redundante. Solo `idx_follows_followee` (para contar seguidores por `followee_id`, que la PK no cubre como primer componente).

**Consecuencias:** Un índice menos que mantener; el test `TestFeedUsesIndexes` verifica que ninguna query del feed haga SCAN de tabla. Lección general: siempre validar con EXPLAIN QUERY PLAN antes de crear índices "de manual".