# cdc

Red social retro: microblogging (posts cortos) + posts largos con votos, comunidades y comentarios. Inspirada en el estilo de identi.io y Taringa, con estética **flat retro** (naranja damasco, bordes cuadrados, colores sólidos) y máxima liviandad: **un solo binario, SQLite embebido, cero JavaScript de frameworks**.

## Stack

| Componente | Elección |
|---|---|
| Backend | Go (net/http stdlib) → **binario único** con templates y estáticos embebidos |
| Base de datos | SQLite (WAL) vía GORM + driver pure Go (sin CGO) |
| Templates | html/template (server-side rendering, autoescape) |
| Interactividad | HTMX 2.x (vendored, ~50 KB) |
| Estilos | Tailwind CSS v4 (CLI standalone, CSS ~10 KB) |
| Auth | argon2id + cookie firmada HMAC (sesiones sin estado) |

Documentación: [arquitectura](docs/architecture.md) · [base de datos](docs/database.md) · [decisiones (ADRs)](docs/decisions.md) · [plan de implementación](docs/superpowers/plans/2026-09-12-comunidad-retro.md)

## Requerimientos

- Go ≥ 1.22 (probado con 1.27)
- `make`, `curl` (solo para generar el CSS la primera vez)

## Setup y uso

```bash
brew install go            # si no tenés Go
make build                 # descarga Tailwind CLI, genera CSS y compila ./cdc
make run                   # build + arranca en :8080
```

Abrí http://localhost:8080. El primer arranque crea `data/cdc.db` con datos demo (no hace falta registrarse para mirar; probá con `admin` / `demo1234`).

## Configuración (env vars)

| Variable | Default | Descripción |
|---|---|---|
| `CDC_PORT` | `8080` | Puerto del servidor |
| `CDC_DB_PATH` | `data/cdc.db` | Ruta del archivo SQLite |
| `CDC_SECRET` | (dev, con warning) | Secreto de firma de sesiones y CSRF. **Obligatorio en producción.** |

## Comandos útiles

```bash
make test    # go test ./... (genera el CSS primero)
make vet     # go vet ./...
make css     # solo regenerar el CSS (Tailwind standalone, sin Node)
make run     # build + servir
```

## Funcionalidades

- Registro / login / logout con CSRF
- Feed con 3 pestañas: **recientes · populares · siguiendo** (paginación por cursor, sin OFFSET)
- **Buscador** de usuarios y posts (`/buscar?q=…`, con escape de wildcards LIKE)
- Posts cortos (≤300 caracteres) y largos (título + contenido ≤10.000, con comunidad)
- Votos ↑↓ atómicos (puntos denormalizados en la misma transacción)
- **Comunidades** (`/c/{slug}`) con botón seguir/dejar de seguir (HTMX)
- **Sidebar**: seguidos, mis comunidades, sugerencias de usuarios con más posts y comunidades
- Perfiles con stats, avatares identicon generados (sin imágenes)
- Header "isla" flotante y sticky con buscador y botón "+ crear post"
- Comentarios (≤1.000), "cargar más" con HTMX
- gzip en todo, cache headers en estáticos, queries verificadas con EXPLAIN QUERY PLAN

## Estructura

```
cmd/server/        entrypoint
internal/
  config/          env vars
  models/          modelos GORM
  db/              conexión, PRAGMAs, índices, seed
  auth/            argon2, sesiones HMAC, CSRF
  http/            servidor, middleware, handlers, render, identicon
web/
  embed.go         go:embed (templates + estáticos)
  templates/       layout + páginas + partials HTMX
  static/          input.css (tema) → style.css (generado), htmx.min.js
docs/              architecture, database, decisions (ADRs), plan
```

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

Imágenes subidas, búsqueda full-text (FTS5), notificaciones, edición/borrado de posts, rate limiting, migraciones SQL versionadas (goose), dark mode.