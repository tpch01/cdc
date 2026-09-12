# Arquitectura de cdc

cdc es una red social híbrida (microblogging + posts largos con votos y comunidades) con estética retro flat. Este documento describe el diseño del sistema.

## 1. Stack y principios

| Capa | Elección | Razón |
|---|---|---|
| Runtime | Go ≥ 1.22 (binario único, `go:embed`) | Sin dependencias de runtime, arranque instantáneo |
| HTTP | `net/http.ServeMux` stdlib | Routing por método + wildcards desde Go 1.22 |
| ORM | GORM + `glebarez/sqlite` | Pure Go, sin CGO |
| BD | SQLite WAL | Un archivo, sin servidor, transacciones ACID |
| Templates | `html/template` stdlib | Autoescape de HTML por defecto |
| Interactividad | HTMX 2.x (vendored, ~50 KB) | 4 interacciones sin frameworks JS |
| Estilos | Tailwind v4 (CLI standalone) | CSS de solo clases usadas (~10 KB) |
| Auth | argon2id + cookies HMAC | Sin estado de sesión en servidor |

**Principios:** server-side rendering por defecto; JS solo donde la UX lo exige (HTMX); una sola dependencia nueva solo si es imprescindible; todo lo que se puede generar (avatares, CSS, HTML) se genera, no se guarda.

## 2. Pipeline de request

```
Browser ──HTTP──> logger ──> recover ──> gzip ──> sesión ──> CSRF (POST autenticados)
                                                     │
                                                     └─> handler (GORM/SQLite)
                                                          └─> html/template
                                                               └─> página completa o partial HTMX
```

Cadena exacta en `withMiddleware` (internal/http/middleware.go):

1. **logger** — método, path, duración.
2. **recover** — convierte panics en 500.
3. **gzip** — comprime respuestas si `Accept-Encoding: gzip` (agrega `Vary`).
4. **sesión** — lee la cookie firmada, resuelve el usuario (1 query por PK) y lo deja en el contexto.
5. **CSRF** — en POSTs con sesión, valida el token (`campo csrf` o header `X-CSRF-Token`).

Los estáticos (`/static/*`) pasan por la misma cadena con `Cache-Control: public, max-age=86400`.

## 3. Layout de paquetes

```
cmd/server/main.go            wiring: config → db → seed → servidor → listen
internal/config/config.go     env vars (CDC_PORT, CDC_DB_PATH, CDC_SECRET)
internal/models/models.go     User, Community, Post, Vote, Follow, Comment
internal/db/db.go             apertura, PRAGMAs, AutoMigrate, índices
internal/db/seed.go           datos demo (idempotente)
internal/auth/auth.go         argon2id, firma/verificación de sesión, CSRF
internal/http/server.go       Server, rutas, middleware chain
internal/http/render.go       templates (un set por página), funcs (relTime, num, avatar, preview, dict)
internal/http/middleware.go   logger, recover, gzip, sesión, CSRF, estáticos
internal/http/feed.go         query del feed (3 tabs) + enriquecido de posts
internal/http/handlers_*.go   auth, feed, posts, vote, follow, profile, community, comments, avatar
internal/http/identicon.go    generador de avatares SVG
web/embed.go                  go:embed de templates y estáticos (paquete cdc/web)
web/templates/                base.html + 6 páginas + 6 partials
web/static/                   input.css (tema), style.css (generado), htmx.min.js
```

**Templates:** `html/template` no soporta herencia ni invocación dinámica de bloques, así que al arrancar se parsean 6 sets (base + página + partials), uno por página. `render(w, r, "index"|"login"|...)` ejecuta el layout de ese set. Los partials (voto, botón seguir, feed, comentario, composer, post_card) están en todos los sets.

## 4. Modelo de interacción HTMX

Solo 4 endpoints devuelven partials (HTML fragmentado, no JSON):

| Interacción | Request | Respuesta | Swap |
|---|---|---|---|
| Votar ↑↓ | `POST /posts/{id}/vote?dir=up\|down` (hx-post) | partial `vote` (score + botones con estado) | `#vote-{id}` outerHTML |
| Seguir/dejar | `POST /users/{username}/follow` | partial `follow_button` | `#follow-{username}` outerHTML |
| Cargar más | `GET /?tab=…&cursor=…` con `HX-Request` | partial `feed_items` (posts + botón nuevo si hay más) | `#load-more` outerHTML |
| Comentar | `POST /posts/{id}/comments` | 303 redirect al post | — (sin HTMX) |

El botón "cargar más" se reemplaza a sí mismo: el partial de respuesta incluye los posts nuevos y, si hay más, un botón nuevo con el siguiente cursor (`hx-target="#load-more" hx-swap="outerHTML"`). Cuando no hay más, el botón desaparece.

**Criterio `HX-Request`:** los handlers del feed y de comunidades devuelven el partial cuando el header `HX-Request` está presente, y la página completa en caso contrario. Cero JavaScript propio: los formularios HTMX llevan el token CSRF en un input oculto que htmx serializa automáticamente.

## 5. Paginación por cursor

`feedQuery` (internal/http/feed.go) trae `feedLimit+1 = 21` filas; si hay 21, recorta a 20 y reporta `hasMore`.

- **Recientes:** `WHERE id < ? ORDER BY created_at DESC, id DESC` — cursor = último `id`.
- **Populares:** `WHERE points < ? OR (points = ? AND id < ?) ORDER BY points DESC, id DESC` — cursor tupla `"points-id"` (estable ante empates).
- **Siguiendo:** `JOIN follows ON …` + mismo cursor de id que recientes.

Sin `OFFSET`: las páginas siguientes son O(log n) con los índices `idx_posts_created` / `idx_posts_popular` (verificado en `TestFeedUsesIndexes` con EXPLAIN QUERY PLAN).

## 6. Enriquecido de posts (anti N+1)

`enrich(posts, uid)` agrega a cada post: username del autor, slug/nombre de comunidad, contador de comentarios y mi voto. Se hace con 4 queries por lote (`WHERE id IN (…)`), no una por post:

1. Autores (batch `users`)
2. Comunidades (batch, solo si hay `community_id`)
3. Contadores de comentarios (`GROUP BY post_id`)
4. Mis votos (`WHERE user_id = ? AND post_id IN (…)`)

## 7. Seguridad

- **Contraseñas:** argon2id (`m=64MiB, t=3, p=4`), formato `argon2id$m=…,t=…,p=…$salt$hash` con sal aleatoria de 16 bytes; verificación con `hmac.Equal` (tiempo constante).
- **Sesiones:** cookie firmada HMAC-SHA256 (`HttpOnly`, `SameSite=Lax`, TTL 30 días, `Secure` recomendado detrás de TLS). La firma detecta manipulación y expiración.
- **CSRF:** token determinístico por usuario (`HMAC(secret, userID)`), validado en todo POST autenticado. Formularios clásicos e HTMX lo incluyen.
- **Inyección SQL:** 100% queries parametrizadas (GORM); nombres de tablas/columnas fijos en el código. Checks `kind`, `value` y longitud en la BD como segunda línea.
- **XSS:** `html/template` autoescapa todo; los posts son texto plano (sin HTML), así que no hay markdown que sanitizar.
- **Validación de entrada:** username `^[a-z0-9_]{3,20}$` (normalizado a minúsculas), password ≥ 8, short ≤ 300, título ≤ 120, largo ≤ 10.000, comentario ≤ 1.000, bio ≤ 200 (runas).
- **Sin información interna en errores:** los mensajes de error al usuario nunca exponen detalles de la BD.

## 8. Rendimiento

| Medida | Valor |
|---|---|
| Home con seed (benchmark) | ~574 µs/página (20 posts + enriquecido) |
| CSS servido | ~10 KB minificado, cache 24 h |
| JS servido | 50 KB (htmx), cache 24 h |
| Avatares | SVG generado en µs, cache 24 h |
| Páginas siguientes | O(log n) vía cursor + índices |

- gzip en todas las respuestas textuales (`Vary: Accept-Encoding`).
- `MaxOpenConns(1)` en SQLite (evita contención de escritura; WAL permite lecturas concurrentes igual).
- Binario único: templates y estáticos embebidos; `data/cdc.db` es el único archivo mutable.

## 9. Operación

- **Config:** `CDC_PORT` (8080), `CDC_DB_PATH` (data/cdc.db), `CDC_SECRET` (secreto de firma; en dev se usa uno fijo con warning).
- **Build:** `make build` (genera CSS con Tailwind y compila el binario `./cdc`).
- **Seed:** automático e idempotente en el primer arranque (6 usuarios, 4 comunidades, 15 posts).
- **Backups:** `sqlite3 data/cdc.db "VACUUM INTO 'backup.db'"` — seguro en caliente con WAL.
- **Logs:** access log (método, path, duración) + eventos de registro/seed.

## 10. Fuera de alcance (v2)

Imágenes subidas, búsqueda full-text (FTS5), notificaciones, edición/borrado de posts, rate limiting, moderación, modo oscuro, API JSON pública.