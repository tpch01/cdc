# Arquitectura de cdc

cdc es una red social híbrida (microblogging + posts largos con votos y comunidades) con estética retro flat. Este documento describe el diseño del sistema.

## 1. Stack y principios

| Capa | Elección | Razón |
|---|---|---|
| Runtime | Go ≥ 1.27 (binario único, `go:embed`) | Sin dependencias de runtime, arranque instantáneo |
| HTTP | `net/http.ServeMux` stdlib | Routing por método + wildcards desde Go 1.22 |
| ORM | GORM + `glebarez/sqlite` | Pure Go, sin CGO |
| BD | SQLite WAL | Un archivo, sin servidor, transacciones ACID |
| Templates | `html/template` stdlib | Autoescape de HTML por defecto |
| Interactividad | HTMX 2.x (vendored, ~50 KB) | 4 interacciones sin frameworks JS |
| Estilos | Tailwind v4 (CLI standalone, versión pinneada) | CSS de solo clases usadas (~37 KB, ~7 KB gzip) |
| Auth | argon2id + cookies HMAC | Sin estado de sesión en servidor |

**Principios:** server-side rendering por defecto; JS solo donde la UX lo exige (HTMX); una sola dependencia nueva solo si es imprescindible; todo lo que se puede generar (avatares, CSS, HTML) se genera, no se guarda.

## 2. Pipeline de request

```
Browser ──HTTP──> security headers ──> body limit ──> logger ──> recover ──> gzip ──> sesión ──> CSRF (POST autenticados)
                                                                                                   │
                                                                                                   └─> handler (GORM/SQLite)
                                                                                                        └─> html/template
                                                                                                             └─> página completa o partial HTMX
```

Cadena exacta en `withMiddleware` (internal/server/middleware.go), de más externo a más interno:

1. **security headers** — CSP (`script-src 'self'`, htmx corre con `allowEval:false` e `includeIndicatorStyles:false`), `X-Content-Type-Options`, `X-Frame-Options`, `Referrer-Policy` y HSTS bajo TLS. Se aplican incluso en rechazos tempranos (403 de CSRF, 429).
2. **body limit** — `MaxBytesReader` de 1 MiB en POSTs.
3. **logger** — método, path, duración (también de los rechazos tempranos).
4. **recover** — convierte panics (incluidos los de sesión/CSRF/gzip) en 500.
5. **gzip** — comprime respuestas si `Accept-Encoding: gzip` (agrega `Vary`).
6. **sesión** — lee la cookie firmada, resuelve el usuario (1 query por PK) y lo deja en el contexto.
7. **CSRF** — comprueba el origen y valida el token (`campo csrf` o header `X-CSRF-Token`) en todo POST. En las visitas anónimas el token se vincula a una cookie aleatoria (ADR-46).

Los errores de BD y de render se loguean y muestran la página 500; las rutas inexistentes caen en un catch-all que renderiza la 404 (el feed se registra como `GET /{$}` para no capturar subrutas). Los estáticos (`/static/*`) pasan por la misma cadena con `ETag` + revalidación 304.

## 3. Layout de paquetes

```
cmd/server/main.go            wiring: config → db → seed → servidor → shutdown ordenado
internal/config/config.go     env vars (CDC_PORT, CDC_DB_PATH, CDC_SECRET, CDC_DEV, CDC_TRUST_PROXY, CDC_BASE_URL)
internal/models/models.go     User, Community, Post, Vote, Follow, CommunityFollow, Comment, CommentVote,
                              SavedPost, HiddenPost, Block, CommunityVisit, Notification, Message, UserPrefs, Report
internal/db/db.go             apertura, PRAGMAs, AutoMigrate, índices
internal/db/seed.go           datos demo (idempotente)
internal/auth/auth.go         argon2id, firma/verificación de sesión, CSRF
internal/server/server.go     Server, rutas, ctx de usuario
internal/server/middleware.go logger, recover, gzip, sesión, CSRF, presence
internal/server/static.go     estáticos embebidos con ETag y 304
internal/server/render.go     parseo y ejecución de templates (un set por página)
internal/server/pages.go      armado de Page (usuario, CSRF, query, comunidades)
internal/server/pagination.go paginación numerada ([1][2][3]…[N]), ventana de páginas y helper `paginate` (COUNT + LIMIT/OFFSET)
internal/server/recent.go     cookie de últimos visitados (ADR-10)
internal/server/info.go       páginas de información (bienvenida, faq, reglas, soporte, acerca, legal, noticias, blog)
internal/server/viewmodels.go structs de vista (Page, FeedData, PostData, …)
internal/server/format.go     funcs de template (relTime, absTime, num, rank, body, bodyIn, …)
internal/server/feed.go       handler del feed, queries, enrich anti N+1 y estadísticas
internal/server/sidebar.go    datos de los rails de usuario y del sitio
internal/server/errors.go     páginas 404/500 y logging de errores
internal/server/seo.go        robots.txt y sitemap.xml
internal/server/              auth.go, posts.go, comments.go, votes.go, comment_votes.go,
                              follows.go, community.go, communities.go, community_visits.go,
                              popular.go, slug.go, profile.go, search.go, saves.go, blocks.go,
                              notifications.go, messages.go, moderation.go, post_edit.go,
                              avatar.go, covers.go, settings.go, settings_account.go,
                              user_prefs.go, ratelimit.go
internal/identicon/identicon.go  generador de avatares SVG
internal/cover/cover.go       generador de portadas SVG por ID
web/embed.go                  go:embed de templates y estáticos (paquete cdc/web)
web/templates/                base.html + 22 páginas + partials
web/static/                   input.css (paletas y componentes), style.css (generado), htmx.min.js, htmx-errors.js, theme.js
```

**Convenciones de nombres.** Un concepto, una palabra (glosario en `docs/design.md`): los handlers de página se llaman `handle<Page>` según el template que renderizan (`handleFeed` → `feed.html`, `handleCommunity` → `community.html`), las acciones `handle<Recurso><Acción>` (`handlePostCreate`, `handleCommentVote`, `handleUserFollow`) y los helpers internos verbo + sustantivo (`pointsByUser`, `lastComments`). Los identificadores van en inglés; la copia y las URLs, en español. Quedan prohibidos como sinónimos `board`, `categoría`, `tema` (como post), `respuesta`, `favorito`, `karma` e `hilo`.

**Templates:** `html/template` no soporta herencia ni invocación dinámica de bloques, así que al arrancar se parsean 22 sets (base + página + partials), uno por página. `render(w, r, "feed"|"login"|...)` ejecuta el layout de ese set. Los partials (fila de post, fila de comunidad, comentario, votos, pager, composer, botones de seguir y rails de usuario/sitio/comunidad) están en todos los sets. Un test de consistencia verifica que cada template de página tenga su set y cada asset embebido su content-type. El diseño visual está especificado en `docs/design.md`.

## 4. Modelo de interacción HTMX

Ocho endpoints devuelven partials (HTML fragmentado, no JSON); la navegación y la paginación son páginas completas:

| Interacción | Request | Respuesta | Swap |
|---|---|---|---|
| Votar post | `POST /posts/{id}/vote?dir=up\|down` (hx-post) | partial `vote` | `#vote-{id}` outerHTML |
| Votar comentario | `POST /comments/{id}/vote?dir=up\|down` (hx-post) | partial `comment_vote` | `#cvote-{id}` outerHTML |
| Seguir/dejar | `POST /u/{username}/follow`, `POST /c/{slug}/follow` | partials `follow_button` / `follow_community_button` | `#follow-…` outerHTML |
| Guardar/ocultar | `POST /posts/{id}/save`, `POST /posts/{id}/hide` (hx-post) | partials `save_button`/`hide_button`, o vacío si el target es la fila | `#save-{id}`/`#hide-{id}` o la fila (`post-{id}`) |
| Bloquear | `POST /u/{username}/block` (hx-post desde el perfil) | partial `block_button`; sin HTMX, 303 a `/settings` | `#block-…` outerHTML |
| Buscar al tipear | `GET /buscar/sugerencias?q=…` (hx-get, debounce 250 ms) | partial `suggestions` | `#sugerencias` innerHTML |
| Crear comunidad | `POST /comunidades` (con `name` y `description`) | 303 a `/c/{slug}`; 422 con el form | — (sin HTMX) |
| Comentar | `POST /posts/{id}/comments` (con `parent_id` opcional) | 303 al enlace del comentario; 422 con el detalle y el borrador | — (sin HTMX) |
| Paginar | `GET /?tab=…&pagina=N`, `GET /c/{slug}?pagina=N` | página completa numerada | — |

**Criterio `HX-Request`:** los partials listados arriba, y solo ellos; los handlers que además reciben formularios clásicos (guardar, ocultar, bloquear, comentar) responden 303 o re-renderizan la página cuando no hay HTMX. Los formularios HTMX llevan el token CSRF en un input oculto que htmx serializa automáticamente, y `method`/`action` equivalentes: sin JS el POST sigue siendo POST (no filtra el token por query). `hx-disabled-elt` + `.htmx-request` evitan el doble click. JavaScript propio mínimo: `static/js/htmx-errors.js` muestra en un toast (`#htmx-toast`) los errores 4xx/5xx de peticiones htmx, que htmx no swapea por defecto; `static/js/theme.js` aplica la paleta y el modo desde las cookies antes del primer paint (ADR-12). `static/js/header.js` mide la cabecera antes de que el navegador resuelva las anclas y actualiza el margen de desplazamiento si cambia su altura.

## 5. Paginación numerada

Decisión registrada en **ADR-9**. `feedQuery` (internal/server/feed.go) usa `LIMIT n OFFSET (pagina-1)*n` + un `COUNT(*)` para el total, con `n` = 20 por defecto o el tamaño pedido en `/settings` (20/30/50, cookie `cdc_por_pagina` — ADR-27):

- **Recientes:** `ORDER BY created_at DESC, id DESC` (`idx_posts_created`).
- **Destacados:** `ORDER BY points DESC, id DESC` (`idx_posts_popular`).
- **Activos (bump):** `ORDER BY last_comment_at DESC, id DESC` (`idx_posts_bump`).
- **Siguiendo:** `JOIN follows` + orden por fecha.
- **Comunidades:** `WHERE community_id = ? ORDER BY last_comment_at DESC, id DESC` (`idx_posts_comm_bump`).

`pagination()` arma los links `[1][2][3]…[N]` (ventana de ±2 con extremos), `« anterior` y `siguiente »`; una página fuera de rango da 404. `TestFeedBaseUsesIndexes` verifica los planes con EXPLAIN QUERY PLAN. El costo de OFFSET crece en páginas profundas, aceptado y documentado en el ADR.

## 6. Enriquecido de posts (anti N+1)

`enrich(posts, uid)` agrega a cada post: username y puntos del autor, slug/nombre de comunidad, contador de comentarios y mi voto. Se hace con 5 queries por lote (`WHERE id IN (…)`), no una por post:

1. Autores (batch `users`)
2. Puntos por autor (`SUM(posts.points) GROUP BY author_id`)
3. Comunidades (batch, solo si hay `community_id`)
4. Contadores de comentarios (`GROUP BY post_id`)
5. Mis votos (`WHERE user_id = ? AND post_id IN (…)`)

## 7. Seguridad

- **Contraseñas:** argon2id (`m=64MiB, t=3, p=4`), formato `argon2id$m=…,t=…,p=…$salt$hash` con sal aleatoria de 16 bytes; verificación con `hmac.Equal` (tiempo constante).
- **Sesiones:** cookie firmada HMAC-SHA256 (`HttpOnly`, `SameSite=Lax`, TTL 30 días, `Secure` automático bajo TLS o, con `CDC_TRUST_PROXY=1`, `X-Forwarded-Proto: https`). La firma detecta manipulación y expiración, y el payload lleva la versión de sesión del usuario (ADR-28): cambiar la contraseña o cerrar las demás sesiones incrementa `users.session_version` solo si todavía coincide con la del request autenticado. La cookie actual se firma con esa versión exacta (ADR-46).
- **CSRF:** los formularios clásicos y HTMX incluyen el token. Para las visitas anónimas, el servidor firma un nonce aleatorio del navegador y envía el HTML completo con `Cache-Control: private, no-store`. `http.CrossOriginProtection` comprueba el origen de las solicitudes mutantes (ADR-46).
- **Headers:** CSP restrictiva (htmx con `allowEval:false` e `includeIndicatorStyles:false`, sin estilos inline), `X-Content-Type-Options: nosniff`, `X-Frame-Options: DENY`, `Referrer-Policy: same-origin` y HSTS cuando `isHTTPS` (TLS directo o XFP con proxy confiable).
- **Inyección SQL:** 100% queries parametrizadas (GORM); nombres de tablas/columnas fijos en el código. Checks `kind`, `value` y longitud en la BD como segunda línea.
- **XSS:** `html/template` autoescapa todo; los posts son texto plano (sin HTML), así que no hay markdown que sanitizar.
- **Rate limit:** por IP con ventana deslizante en auth (10/min), creación de comunidades (5/h), sugerencias (90/min), mensajes (20/h), cuenta (10/h), publicaciones y comentarios (60/h) y acciones sobre contenido —votos, guardar, ocultar, seguir y bloquear— (600/h).
- **Validación de entrada:** username `^[a-z0-9_]{3,20}$` (normalizado a minúsculas), password ≥ 8, short ≤ 300, título ≤ 120, largo ≤ 10.000, comentario ≤ 1.000, bio ≤ 200 (runas), nombre de comunidad 3–60 y descripción ≤ 200.
- **Contenido rico:** `formatBody` (y `bodyIn` para el perfil) escapa primero y recién después convierte `>>123` en links y las líneas `>` en greentext; nunca se inyecta HTML del usuario (tests con `<script>`).
- **Recientes:** la cookie `cdc_recent` guarda los últimos 5 posts visitados (`HttpOnly`, `SameSite=Lax`, 30 días, `Secure` bajo TLS). No va firmada: los IDs se validan contra la base al renderizar el rail (ADR-10).
- **Preferencias:** presentación y lectura en cookies por dispositivo (allowlist en `settings.go`, default en código) que solo cambian atributos `data-*` de `<html>`; cuenta, avisos y privacidad en `user_prefs` (ADR-27). Nada de lo que llega del formulario se guarda sin validar.
- **Sin información interna en errores:** los mensajes de error al usuario nunca exponen detalles de la BD.
- **Open redirect:** el `?next=` de login/registro se valida con `safeNext` (ruta interna: empieza con `/`, sin `//` ni `\`) antes de usarlo como `Location`.
- **Roles:** `users.is_admin` se sincroniza con `CDC_ADMIN` en el arranque (ADR-33). Los handlers de moderación y el borrado ajeno chequean el flag; sin rol, la ruta responde 404 (no revela la cola) y el link del header no se renderiza.

## 8. Rendimiento

| Medida | Valor |
|---|---|
| Home con seed | ~0,9 ms/página en `BenchmarkFeedPage` (20 posts + enrich + rails) |
| CSS servido | ~37 KB minificado (~7 KB gzip), revalidación por ETag |
| JS servido | 50 KB (htmx), revalidación por ETag |
| Avatares y portadas | SVG generado en µs, cache 24 h |
| Páginas | `LIMIT/OFFSET` + `COUNT(*)`; `TestFeedBaseUsesIndexes` y `TestProfileVotesUsesIndex` validan el uso de índices |
| Popular | recientes por `idx_posts_created` y más puntos por `idx_posts_popular`; `TestPopularUsesIndexes` valida los planes |

- gzip en todas las respuestas textuales (`Vary: Accept-Encoding`).
- Rails: el rail del usuario son 6 queries (puntos, avisos sin leer, mensajes sin leer, siguiendo, comunidades y sugerencias) y el del sitio 5 (stats en 1 query, top usuarios, comunidades y último visitado), que usan el feed, el post, `/popular` y `/comunidades`; las páginas sin rail no consultan ninguno (info y auth usan `barePage`).
- `MaxOpenConns(1)` en SQLite (evita contención de escritura; WAL permite lecturas concurrentes igual).
- `last_seen` se escribe con throttle de 60 s por usuario (evita un write por request).
- Notificaciones: `notify()` lee `user_prefs` por PK dentro de la transacción (una lectura por aviso candidato); sin fila rige el default y el aviso se crea igual.
- Bloqueos: los filtros de visibilidad son subconsultas `NOT IN` sobre `blocks` (autores bloqueados) dentro de las consultas existentes; la PK `(blocker_id, blocked_id)` y `idx_blocks_blocked` cubren las dos direcciones (ADR-29).
- Sitemap: los perfiles con `profile_noindex` se excluyen de la consulta, la página del perfil agrega `meta robots noindex` y el XML se cachea en memoria 1 h (por URL base, mapa acotado).
- Binario único: templates y estáticos embebidos; `data/cdc.db` es el único archivo mutable.

## 9. Operación

- **Config:** `CDC_PORT` (8080), `CDC_DB_PATH` (data/cdc.db), `CDC_SECRET` (secreto de firma; en dev se usa uno fijo con warning), `CDC_DEV=1` (secreto de ejemplo y seed demo), `CDC_TRUST_PROXY=1` (rate limit detrás de un proxy propio) y `CDC_BASE_URL` (URL pública para robots/sitemap). `Load()` valida puerto, ruta de la base, secreto (≥ 16 caracteres) y `CDC_BASE_URL` (http/https con host) antes de arrancar.
- **Build:** `make build` (genera CSS con Tailwind y compila el binario `./cdc`). Dev: `make dev` recompila y reinicia con `air` al cambiar código, templates o estáticos; tras tocar `web/static/css/input.css` hay que correr `make css` para regenerar el CSS. Docker: `Dockerfile` multi-stage con usuario no root y volumen `/data` para la BD.
- **Shutdown:** SIGINT/SIGTERM drena requests (timeout 5 s), ejecuta `PRAGMA optimize` y cierra SQLite.
- **CI:** GitHub Actions corre `go vet`, `go test -race` y `golangci-lint` (govet, staticcheck, ineffassign, unused).
- **Seed:** solo con `CDC_DEV=1`, idempotente (6 usuarios, 4 comunidades, 15 posts con comunidad, comentarios anidados, votos de posts y comentarios, follows de usuarios y comunidades, guardados, oculto, bloqueo, mensajes, avisos, preferencias y visitas demo).
- **Presencia:** online = `last_seen >= now-300`; alimenta el bloque de estadísticas.
- **Backups:** `sqlite3 data/cdc.db "VACUUM INTO 'backup.db'"` — seguro en caliente con WAL.
- **Logs:** access log (método, path, status, duración e IP), errores internos, panics con stack y eventos de registro/seed.
- **SEO:** `GET /robots.txt` y `GET /sitemap.xml` (posts, usuarios y comunidades). La URL base sale de `CDC_BASE_URL` (si no está, del request) y ambos se cachean 1 h.

## 10. Sistema visual

Especificado en `docs/design.md` ("tablón": Taringa + Reddit con piel retro 4chan). Tokens azules en `web/static/css/input.css` (`@theme`): fondo `#EFF6FF`, bloque `#DBEAFE`, borde `#93C5FD`, título `#2563EB`, link `#2563EB`, nombre `#117743`, greentext `#789922`, alerta `#AF0A0F`.

Componentes (`@layer components`): `.post`, `.comment` (anidado con indentación), `.row` y `.community-post` (listas densas), `.catalog-grid/.catalog-item`, `.rank-row`, `.pager` (`[1][2][3]…[N]`), `.vote-btn`, `.quote-link`, `.greentext`, `.thumb`, `.field`, `.select`, `.btn` con `.btn-primary/.btn-following`, `.kind-radio`, y las clases de rango `.rank-novato/.rank-colaborador/.rank-veterano/.rank-leyenda`.

Reglas: sin sombras ni radius, bordes 1px, base 13px, meta en mono 11px, títulos en azul `#2563EB`. El greentext es decorativo (no cumple AA, documentado); el resto del texto en negro sobre fondos claros sí cumple.

**Layouts:** `Page.Layout` elige el esqueleto (`tablon`, `documento` o `auth`); `base.html` renderiza los rails solo en el tablón y cada página del tablón suma el rail del sitio en su propio `<aside>`. `TestPageLayouts` lo verifica por página.

## 11. Fuera de alcance (v2)

Imágenes subidas, búsqueda full-text (FTS5), edición/borrado de posts, moderación y API JSON pública.
