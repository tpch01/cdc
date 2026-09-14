# Lineamiento de trabajo — cdc

Red social retro: tablón híbrido Taringa + Reddit con piel de 4chan viejo (Yotsuba).
Un solo binario Go, SQLite embebido, HTMX, templates server-side, cero frameworks JS.
Documentación de diseño y arquitectura en `docs/`.

## Comandos clave

| Comando | Qué hace |
|---|---|
| `make build` | Genera CSS y compila `./cdc` |
| `make run` | Build + sirve en :8080 |
| `make test` | `go test ./...` |
| `make test-race` | `go test -race ./...` |
| `make vet` | `go vet ./...` |
| `make css` | Regenera `web/static/css/style.css` (Tailwind standalone) |
| `make verify` | vet + test-race + build (lo que exige CI y el pre-commit) |
| `make hooks` | Activa los git hooks locales (`.githooks/pre-commit`) |

## Ramas

```
main        → estable, deployable (solo release cuts)
develop     → integración diaria (solo merges)
feature/*   → nuevas funcionalidades
fix/*       → bugfixes
refactor/*  → refactors sin cambio de comportamiento
```

- El trabajo diario va en `feature/*`, `fix/*` o `refactor/*` partiendo de `develop`.
- Merge a `develop` cuando la unidad esté lista (commits chicos = fast-forward; unidades grandes = `--no-ff`).
- Merge a `main` con `--no-ff` cuando `develop` acumule varias unidades y se quiera un release.
- Mensajes de merge: `merge: <descripción>` (no conventional, intencional).
- Primer paso después de clonar: `make hooks`.

## Commits: Conventional Commits estricto

Formato: `<tipo>(<scope>): <descripción corta>`

Tipos permitidos:

| Tipo | Uso |
|---|---|
| `feat` | Funcionalidad nueva para el usuario |
| `fix` | Corrección de bug |
| `refactor` | Cambio sin fix ni feat |
| `docs` | Solo documentación |
| `test` | Solo tests |
| `style` | Formato sin cambio lógico |
| `chore` | Herramientas, configs, deps |
| `build` | Sistema de build (Makefile, Dockerfile) |
| `perf` | Mejora de performance |
| `ci` | Pipelines de CI |

Scopes válidos (obligatorio salvo cambios globales obvios):

- Paquetes: `auth`, `server`, `db`, `models`, `config`, `identicon`, `cover`
- Dominios: `info`, `posts`, `comments`, `votes`, `follows`, `communities`, `profile`, `saves`, `search`, `tops`, `feed`, `sidebar`
- Infra: `makefile`, `dockerfile`, `ci`, `lint`, `deps`
- Múltiples scopes: separados por coma, ej. `refactor(models,db,auth)`

Descripción corta: imperativo en español, ≤ 72 caracteres, sin mayúscula inicial, sin punto final.

```text
fix(info): parsear plantillas de blog y noticias
refactor(http→server): mover internal/http a internal/server con handlers nuevos
```

Cuerpo (opcional): separado por línea en blanco, explica el por qué (no el qué), wrap a ~72 columnas.
Footer (opcional): `Refs: #123` o `Closes: #123` cuando haya issues.

## Verificación pre-commit

- El hook `.githooks/pre-commit` corre `make verify` (vet + `go test -race -count=1` + build) antes de cada commit. Si falla, aborta.
- Override de emergencia: `git commit --no-verify`, dejando constancia del motivo en el cuerpo del mensaje.

## Lo que NO va en commits

- `cdc` (binario compilado)
- `data/` (base de datos y archivos generados)
- `tools/` (binario de Tailwind CLI)
- `web/static/css/style.css` (generado; commitear solo si se regeneró intencionalmente)

Confirmar con `git status` antes de `git add`.

## Estilo Go

- `gofmt` antes de commitear.
- `go vet ./...` incluido en `make verify`.
- `golangci-lint` corre en CI (`.golangci.yml`): govet, ineffassign, staticcheck, unused.

## Documentación

- Cambios funcionales visibles → actualizar `README.md` y `docs/`.
- Decisiones arquitectónicas → nueva entrada en `docs/decisions.md` (formato ADR).

## Antes de mergear a develop o main

1. `make verify` pasa.
2. `git status` limpio.
3. (Cuando haya remote) CI en verde en la rama.