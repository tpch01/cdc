# cdc

Red social retro: **tablón** híbrido entre Taringa (listas densas, puntos, tops, estadísticas) y Reddit (votos, comentarios anidados, puntos, comunidades) con piel retro de 4chan y paleta azul moderna (`No.`, quotelinks `>>` y greentext `>`). Máxima liviandad: **un solo binario, SQLite embebido, cero JavaScript de frameworks**.

## Stack

| Componente | Elección |
|---|---|
| Backend | Go (net/http stdlib) → **binario único** con templates y estáticos embebidos |
| Base de datos | SQLite (WAL) vía GORM + driver pure Go (sin CGO) |
| Templates | html/template (server-side rendering, autoescape) |
| Interactividad | HTMX 2.x (vendored, ~50 KB) |
| Estilos | Tailwind CSS v4 (CLI standalone, CSS ~24 KB) |
| Auth | argon2id + cookie firmada HMAC (sesiones sin estado) |

Documentación: [diseño](docs/design.md) · [arquitectura](docs/architecture.md) · [base de datos](docs/database.md) · [decisiones (ADRs)](docs/decisions.md)

## Requerimientos

- Go ≥ 1.27
- `make`, `curl` (solo para generar el CSS la primera vez)

## Setup y uso

```bash
brew install go            # si no tenés Go
make build                 # descarga Tailwind CLI, genera CSS y compila ./cdc
make run                   # build + arranca en :8080
```

Abrí http://localhost:8080. El primer arranque crea `data/cdc.db`; `make run`/`make dev` activan `CDC_DEV=1`, que siembra los datos demo (no hace falta registrarse para mirar; probá con `admin` / `demo1234`). Son 18 usuarios, 9 comunidades y ~50 posts con hilos, votos, mensajes y avisos; todas las cuentas usan `demo1234`. Para volver a sembrar desde cero: `make seed` (hace backup de la base y el próximo `make dev`/`run` la carga de nuevo).

## Configuración (env vars)

| Variable | Default | Descripción |
|---|---|---|
| `CDC_PORT` | `8080` | Puerto del servidor |
| `CDC_DB_PATH` | `data/cdc.db` | Ruta del archivo SQLite |
| `CDC_SECRET` | (obligatorio) | Secreto de firma de sesiones y CSRF (mínimo 16 caracteres). Sin él el server no arranca. |
| `CDC_DEV` | `""` | Solo desarrollo: con `1` permite arrancar sin `CDC_SECRET` (secreto de ejemplo) y siembra los datos demo. `make run`/`make dev` lo setean solos. |
| `CDC_TRUST_PROXY` | `""` | Con `1`, el rate limit lee la IP del primer salto de `X-Forwarded-For`. Activalo solo detrás de un reverse proxy propio. |
| `CDC_BASE_URL` | `""` | URL pública (ej. `https://cdc.example`) para `robots.txt` y `sitemap.xml`. Si está vacía se deriva del request. |
| `CDC_ADMIN` | `""` | Usuarios con moderación, separados por coma. En dev, si está vacía, `admin`. Se sincroniza en cada arranque (ADR-33). |

## Comandos útiles

```bash
make test    # go test ./...
make test-race  # go test -race ./...
make vet     # go vet ./...
make css     # solo regenerar el CSS (Tailwind standalone, sin Node)
make run     # build + servir
make seed    # reinicia data/cdc.db (con backup) para resembrar el demo
```

## Funcionalidades

- Registro / login / logout con CSRF y verificación de origen
- Feed con pestañas **recientes · destacados · activos · siguiendo** y **paginación numerada** `[1][2][3]…[N]` (ADR-9)
- **Buscador** de usuarios y posts (`/buscar?q=…`, con tabs `posts`/`usuarios`, escape de wildcards LIKE, paginación numerada; la comparación case-insensitive de SQLite cubre ASCII) y **sugerencias al tipear** en la barra superior (HTMX, hasta 5 usuarios + 5 posts, rate limit por IP)
- Posts cortos (≤300 caracteres) y largos (título + contenido ≤10.000), publicados dentro de una comunidad
- **Edición y borrado de posts** por el autor: conserva el tipo, marca `editado`, y el borrado pide escribir `borrar` y arrastra comentarios, votos, guardados y avisos (ADR-32)
- **Moderación** (ADR-33): admins definidos por `CDC_ADMIN`, reportes de posts y comentarios con motivo, y cola en `/moderacion` para descartar el reporte o borrar el contenido mientras siga pendiente; el admin también puede borrar comentarios ajenos
- Votos ↑↓ de posts **y comentarios** atómicos, con desvoto tocando de nuevo el voto activo (puntos denormalizados en la misma transacción)
- Interacciones HTMX (votos, seguir, guardar, ocultar) que muestran los errores 4xx/5xx en un toast
- En pantallas estrechas, los controles de cuenta se reparten en varias filas y los enlaces a comentarios dejan visible el inicio del comentario bajo la cabecera.
- Foco visible al navegar con teclado y realce del comentario enlazado en todos los temas.
- **Comentarios anidados** con quotelinks `>>123`, greentext `>` y `Responder` que precarga la cita. Los hilos largos se paginan y los enlaces a comentarios abren la página correspondiente
- **Perfil estilo Reddit** con pestañas: overview (posts + comentarios), comentarios, posts, votados +/−, ocultos y guardados (las cuatro últimas solo visibles para el dueño)
- **Guardar y ocultar** posts desde el detalle y desde cada fila; ocultar los saca de feeds, comunidades y búsqueda
- **Comunidades** (`/c/{slug}`) con vista **Lista** (OP + últimos comentarios) y **Catálogo** de portadas
- **/comunidades** como grilla de tarjetas con **todos · popular · recomendadas**: nombre, visitas de la semana, descripción y botón para unirse; **crear comunidad** (slug automático, rate limit) desde la cabecera
- **Popular** (`/popular`): los posts ordenados por **recientes · más puntos · destacados (última semana) · mejores (más comentados)**, con paginación numerada (`/tops` redirige a `/popular`)
- **Puntos y rangos** (Novato → Leyenda) por usuario; rails estilo Reddit (izquierda: tu perfil con **mi perfil** y **salir**, siguiendo, comunidades; derecha: estadísticas, top usuarios, comunidades y **último visitado**); el header solo lleva navegación, ajustes, notificaciones y mensajes
- **Temas y modo oscuro**: 8 temas agrupados por familia en `/settings` (cookies `cdc_tema`/`cdc_theme`), con modo `auto/claro/oscuro`: `azul`; imageboards `yotsuba`, `burichan`, `futaba`; sistemas `aqua`, `luna` y `noventa`; y `frutiger` inspirado en la estética de los 2000. Las pieles usan CSS embebido en el binario.
- **Preferencias de lectura** en `/settings` (ADR-27, alcance en ADR-35): densidad cómoda/compacta (contenido, grillas y rails), ancho fijo/fluido (el tablón), tamaño de texto 12/13/15 (escala el tipo sin zoom del layout), links subrayados, portadas y avatares, rails, "último visitado" (con botón para limpiarlo; apagado no registra ni conserva), tab inicial del feed, cita `>>` al responder y posts por página 20/30/50; todas por cookies, funcionan sin sesión. El panel usa el layout tablón con rails y las secciones van en pestañas (`?tab=apariencia|lectura|cuenta|avisos|privacidad`)
- **Cuenta** en `/settings` (solo con sesión): bio editable (la que muestra el perfil), cambio de contraseña y botón para **cerrar las demás sesiones** sin cambiarla (ADR-28, ADR-35), descarga de datos en JSON y borrado de cuenta con confirmación (cascada en transacción)
- **Avisos y privacidad** en `/settings` (tabla `user_prefs`, ADR-27): silenciar avisos por tipo (votos, comentarios, seguidores), elegir quién puede mandar mensajes (`todos` · `solo a quienes sigo` · `nadie`), pedir no aparecer en el sitemap (`meta robots`) y no figurar como online
- **Bloqueos** (ADR-29): bloquear desde el perfil, efecto mutuo (ni contenido ni perfil ni posts ni comentarios ni menciones), corta follows, avisos y mensajes, y se deshacen desde `/settings`
- **Páginas de información**: `/bienvenida`, `/faq`, `/reglas`, `/soporte`, `/acerca`, `/legal`, `/noticias`, `/blog`, enlazadas desde el footer
- Portadas y avatares SVG generados (sin imágenes), con cache de 24 h
- gzip en todo, ETag en estáticos, avatares y portadas, queries verificadas con EXPLAIN QUERY PLAN
- Páginas 404/500 propias, CSP + headers de seguridad, `robots.txt` y `sitemap.xml`
- Apagado ordenado (SIGINT/SIGTERM + `PRAGMA optimize`)

## Estructura

```
cmd/server/        entrypoint
internal/
  config/          env vars
  models/          modelos GORM
  db/              conexión, PRAGMAs, índices, seed
  auth/            argon2, sesiones HMAC, CSRF
  server/          servidor, middleware, handlers, paginación, render, viewmodels
  identicon/       avatares SVG determinísticos
  cover/           portadas SVG determinísticas
web/
  embed.go         go:embed (templates + estáticos)
  templates/       layout + páginas + partials
  static/          input.css (tokens y paletas) → style.css (generado), htmx.min.js, htmx-errors.js, theme.js
docs/              design, architecture, database, decisions (ADRs), plan
```

## Docker

```bash
docker build -t cdc .
docker run --rm -p 8080:8080 -e CDC_SECRET=cambiame-por-un-secreto-largo -v cdc-data:/data cdc
```

La imagen es multi-stage (Go alpine → alpine), corre como usuario no root y guarda la BD en el volumen `/data`. Para datos demo agregá `-e CDC_DEV=1` (y usá siempre un `CDC_SECRET` propio).

## Límites de validación

| Campo | Límite |
|---|---|
| username | `^[a-z0-9_]{3,20}$` (normalizado a minúsculas) |
| password | ≥ 8 caracteres |
| post corto | ≤ 300 runas |
| título | ≤ 120 runas |
| post largo | ≤ 10.000 runas |
| comentario | ≤ 1.000 runas |
| bio | ≤ 200 runas |

## Roadmap (v2)

Imágenes subidas, búsqueda full-text (FTS5), migraciones SQL versionadas (goose).
