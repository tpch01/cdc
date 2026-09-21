# Diseño de cdc — "tablón"

Híbrido: **Taringa** (listas densas, puntos, tops, estadísticas) + **Reddit** (votos, hilos anidados, karma, comunidades) + **piel retro 4chan** (tipografía chica, links azules, números de post, quotelinks, greentext) con **paleta azul moderna** (fondo azul claro, acentos `#2563EB`).

Este documento es la fuente de verdad visual y de interacción. Si algo no está acá, se define acá antes de programarlo.

## Vocabulario

La UI usa una sola palabra por concepto, y el código la refleja (convenciones en `docs/architecture.md`):

| Se dice | No se dice |
|---|---|
| comunidad (URL `/c/{slug}`) | board, categoría, foro |
| post (corto o largo) | tema, hilo, contenido |
| comentario | respuesta, reply, `R:` |
| guardados (`★`) | favoritos, saves |
| puntos | karma |
| paleta (color del sitio) | — |
| modo (auto/claro/oscuro) | — |

Las acciones conservan su verbo natural: *responder*, *votar*, *seguir*, *guardar*, `ocultar`, *publicar*. El botón **Responder** y la cita `>>123` son verbos y no cambian aunque el bloque se llame "comentarios".

## 1. Tokens

| Token | Valor | Uso |
|---|---|---|
| `--color-fondo` | `#EFF6FF` | fondo de página |
| `--color-bloque` | `#DBEAFE` | bloques de post/respuesta |
| `--color-bloque-hover` | `#BFDBFE` | hover de filas |
| `--color-borde` | `#93C5FD` | bordes de 1px |
| `--color-titulo` | `#2563EB` | títulos, logo, headers |
| `--color-link` | `#2563EB` | links |
| `--color-link-hover` | `#1D4ED8` | hover de links |
| `--color-visitado` | `#6D28D9` | links visitados |
| `--color-nombre` | `#117743` | nombres de usuario (rango base) |
| `--color-greentext` | `#789922` | líneas que empiezan con `>` |
| `--color-alerta` | `#AF0A0F` | errores y puntos negativos |
| `--color-tinta` | `#000000` | texto |

Sin sombras, sin border-radius, bordes de 1px. Tipografía base 13px/1.35 (`Verdana, Geneva, Tahoma, sans-serif`); metadatos y números en mono 11px.

### Temas y modo oscuro

Las paletas se definen como overrides de los tokens: `.tema-{id}` en `<html>` cambia la paleta clara, y `.tema-{id}.dark` aplica el modo oscuro **del mismo tema** (por especificidad CSS gana sobre el `.dark` base de `azul`). Ambos los gestiona `theme.js` según `data-tema` y `data-theme` del `<html>`.

**Temas** (paleta clara, cookie `cdc_tema`):

| Tema | Tokens clave |
|---|---|
| `azul` (default) | los de `@theme` arriba |
| `yotsuba` | fondo `#FFFFEE`, bloque `#F0E0D6`, título `#800000`, link `#0000EE` |
| `verde` | fondo `#F0FDF4`, bloque `#DCFCE7`, título `#166534` |
| `morado` | fondo `#FAF5FF`, bloque `#F3E8FF`, título `#7C3AED` |
| `burichan` | fondo `#D6DAF0`, bloque `#E4E7F5`, título `#0F0C5A` |
| `rojo` | fondo `#FFF5F5`, bloque `#FED7D7`, título `#B91C1C` |
| `rosa` | fondo `#FDF2F8`, bloque `#FCE7F3`, título `#BE185D` |
| `gris` | fondo `#F4F4F5`, bloque `#E4E4E7`, título `#18181B` |
| `cafe` | fondo `#FAF6F1`, bloque `#EDE0D0`, título `#6B4F2E` |
| `naranja` | fondo `#FFF7ED`, bloque `#FFEDD5`, título `#C2410C` |

**Modo oscuro** (cookie `cdc_theme` `auto`\|`claro`\|`oscuro`): cada tema define su paleta oscura en `.tema-{id}.dark` manteniendo su identidad de color (ej. yotsuba oscuro cálido, verde oscuro esmeralda, rojo oscuro carmesí, gris monocromo). La tabla de abajo muestra el base `azul`:

| Token | Valor oscuro (azul) |
|---|---|
| `--color-fondo` | `#0B1322` |
| `--color-bloque` | `#182741` |
| `--color-bloque-hover` | `#22345A` |
| `--color-borde` | `#2E4168` |
| `--color-titulo` | `#60A5FA` |
| `--color-link` | `#60A5FA` |
| `--color-link-hover` | `#93C5FD` |
| `--color-visitado` | `#A78BFA` |
| `--color-nombre` | `#4ADE80` |
| `--color-greentext` | `#A3E635` |
| `--color-alerta` | `#F87171` |
| `--color-white` | `#142033` (superficies `bg-white`) |
| `--color-tinta` | `#E2E8F0` |

Preferencias del usuario en cookies `cdc_tema` (paleta) y `cdc_theme` (modo), editables en `/settings`. `auto` sigue `prefers-color-scheme` con escucha en vivo. Cada tema tiene su propio modo oscuro. Covers e identicons (SVG) mantienen su fondo claro por diseño.

**Rangos** (derivados del karma, `SUM(posts.points)`):

| Rango | Karma | Color |
|---|---|---|
| Novato | 0–9 | `#117743` |
| Aprendiz | 10–99 | `#117743` |
| Colaborador | 100–499 | `#0B5FA5` |
| Veterano | 500–1999 | `#AF0A0F` |
| Leyenda | 2000+ | `#2563EB` |

## 2. Componentes

| Clase | Descripción |
|---|---|
| `.site-header` | barra superior **sticky**: logo, nav por secciones, buscador, ajustes, usuario |
| `.nav-link` | sección del header; `[aria-current=page]` marca la activa |
| `.post-titlebar` | franja bordó con título, para cajas de login/registro |
| `.post` | bloque melocotón con borde: OP del hilo |
| `.post-head` | nombre (color por rango), timestamp, `No.`, votos, responder |
| `.post-body` | contenido con thumb a la izquierda |
| `.comment` | comentario; `.comment .comment` acumula indentación y línea guía |
| `.quote-link` | `>>123` linkificado, azul |
| `.greentext` | línea `>…` en oliva |
| `.thumb` | portada generada, borde 1px |
| `.pts` | puntos como número |
| `.vote` | botones compactos `▲ n ▼` (solo en hilos) |
| `.row` | fila densa del feed: thumb, título, meta, puntos/comentarios |
| `.community-post` | fila de comunidad: OP + últimas respuestas y `R: n` |
| `.catalog-grid` / `.catalog-item` | catálogo de portadas |
| `.rank-row` | fila numerada de `/tops` |
| `.pager` | `[1][2][3]…[N] [siguiente »]` |
| `.tabs` / `.tab` / `.tab-active` | navegación por pestañas (feed y perfil), activa en bordó |
| `.link-btn` | acción chica con aspecto de link (guardar, ocultar, quitar, mostrar) |
| `.sidebar-card` | bloque de rail; con `<details><summary>` se pliega solo (sin JS) |
| `.field`, `.btn`, `.badge` | formularios y etiquetas |

## 3. Reglas de contenido

- Los cuerpos se **escapan primero** y después se decoran: greentext por línea y linkificado de `>>123` (solo dígitos). Nunca se inyecta HTML del usuario.
- Los `>>123` apuntan a `#c{id}` del mismo hilo; en vistas sin el hilo completo (perfil) usan `bodyIn` y apuntan a `/posts/{id}#c{id}`.
- El formulario de respuesta acepta `?quote=123` y precarga `>>123` en el textarea (sin JS).

## 4. Wireframes

### Header y footer

```
┌──────────────────────────────────────────────────────────────────────┐
│ cdc.  Posts Comunidades Tops   [buscar…________]     [ajustes] @yo     │ ← sticky
├──────────────────────────────────────────────────────────────────────┤
│ …                                                                    │
├──────────────────────────────────────────────────────────────────────┤
│ inicio · bienvenida · faq · reglas · soporte · publicidad · prensa   │
│ acerca · comentarios · legal · contacto   © 2026 cdc                 │
└──────────────────────────────────────────────────────────────────────┘
```

### Home (`/`)

```
┌ tu perfil ────────┐  [recientes] destacados activos siguiendo   ┌ estadísticas ──┐
│ ▣ @user           │  ▣ Título del post          12 pts · 3 com  │ miembros/posts │
│   Novato · 12 pts │    @user · #board · hace 2 h                ├ top usuarios ──┤
│ [perfil]           │  ▣ Otro título                    4 pts    │ 1 @user  12pts │
├ siguiendo ────────┤    @otro · #board · hace 4 h                │ … ver /tops    │
│ @a @b …           │  …                                          ├ boards ────────┤
├ mis comunidades ──┤                                             │ #arte #humor   │
│ #arte #humor      │                                             │ ver todas »    │
└───────────────────┘                                             ├ último visitado│
                                                                  │ Título…        │
                                                                  └────────────────┘
                                                                  [1] [2] [3] … »
```

- **Rail izquierdo = tú** (logueado): perfil, siguiendo, mis comunidades, sugerencias. Anónimo: tarjeta "únete a cdc".
- **Rail derecho = el sitio**: estadísticas, top usuarios, boards (top 8 por actividad) y **último visitado** (cookie de los últimos 5 posts).
- Tabs del feed: **recientes · destacados · activos** (+ siguiendo con sesión). `activos` ordena por último comentario (bump).
- Bloques plegables con `<details open>`; listas capadas.

### Login / registro

```
┌─ cdc. — ingresar ──────────────┐   ┌ qué puedes hacer ─┐
│ usuario    [_______________]   │   │ publicar · votar  │
│ contraseña [_______________]   │   │ comentar · citar  │
│ [ entrar ]                     │   ├ la comunidad ─────┤
└────────────────────────────────┘   │ miembros / online │
¿No tienes cuenta? regístrate        ├ cdc. ─────────────┤
                                     │ sin trackers      │
                                     │ demo admin/demo1234│
                                     └───────────────────┘
```

### Board (`/c/{slug}`)

```
#programacion                              [Lista] [Catálogo]   [+ seguir]
──────────────────────────────────────────────────────────────────────
 ▣ Título del hilo                          R: 12 · última: hace 5 min
   @autor · No.15 · 14/09/26(Sun)12:36
   └ >>16 @otro: respuesta más reciente…
   └ >>17 @otra: …
```

Catálogo: grilla de portadas con título y `R: n` debajo.

### Hilo (`/posts/{id}`)

```
No.15  @autor  #board  14/09/26(Sun)12:36:15   ▲12 ▼   [Responder]
▣ contenido del post…
  > línea de greentext
  >>16

  ┌ No.16  @otro  ▲3 ▼
  │ >>15 texto de la respuesta…
  │   ┌ No.17  @otra  ▲0 ▼
  │   └ respuesta anidada…
```

### `/tops`

```
TOPS                                  [día] [semana] [mes] [todo]   ┌ estadísticas ──┐
─────────────────────────────────────────────────────────────      │ miembros/posts │
posts más votados                                                  ├ top usuarios ──┤
 1  Título del post    #board  12 pts                               │ 1 @user  12pts │
 2  …                                                               ├ boards ────────┤
favoritos                                                          │ #arte #humor   │
 1  Título del post    #board  ★ 4                                  ├ último visitado│
 2  …                                                               │ Título…        │
categorías                                                         └────────────────┘
 1  #board  12 posts
usuarios
 1  @user  Novato  12 pts
```

Los cuatro rankings van **apilados** en el main (encabezado en caja + selector de período dentro); a la derecha va el rail del sitio, igual que en el home y el post. Cada ranking tiene 20 puestos: **posts más votados**, **favoritos** (más guardados), **categorías** (más posts) y **usuarios**. El selector de período aplica a todos: ventanas móviles de 24 h / 7 d / 30 d o histórico (`todo`, por defecto). En los rankings del período los números son lo ganado en la ventana (votos, guardados o posts), no el total histórico.

### `/comunidades`

```
COMUNIDADES                   4 comunidades   [crear comunidad]      ┌ destacadas ────┐
────────────────────────────────────────────────────────────       │ #arte  #humor  │
crear comunidad                                                    ├ recientes ─────┤
 nombre [__________] descripción [________________] [crear]         │ #juegos #musica│
últimos temas                                                      ├ estadísticas ──┤
 ▣ Título del tema  @autor #board  3 com · hace 5 min               │ miembros/posts │
últimas respuestas                                                 ├ top usuarios ──┤
 @autor en #board: …                                                │ 1 @user  12pts │
todas las comunidades                                              ├ boards ────────┤
 #tecnologia  posts: 42 · 8  [seguir]                              ├ último visitado│
 #programacion  posts: 31 · 5                                      └────────────────┘
```

- **Crear comunidad** (solo con sesión) es una caja al tope del main, como el composer en un board: nombre + descripción; el slug se genera del nombre. Los anónimos ven la invitación a entrar.
- **Últimos temas** (10 posts recientes de todos los boards) y **últimas respuestas** (10 comentarios recientes con link al ancla del hilo).
- El rail derecho apila lo contextual (**destacadas** = 5 por actividad reciente, **recientes** = 5 por fecha) y debajo el rail del sitio; no es sticky porque el conjunto supera el viewport.
- Debajo queda el directorio completo con posts, miembros y seguir.

### Perfil (`/u/{username}`)

```
[identicon] @user  Leyenda · karma: 352
            bio · posts: 12 · comentarios: 40 · seguidores: 5 · siguiendo: 3 · en cdc desde 14/09/26
            [+ seguir]
──────────────────────────────────────────────────────────────────────
[overview] [comentarios] [posts] [votados +] [votados −] [ocultos] [guardados]
──────────────────────────────────────────────────────────────────────
overview → posts:        ▣ fila de post…                          12 pts · 3 com
           comentarios:  en #board — título del post    3 pts   [ver contexto]
```

- **Pestañas públicas**: overview, comentarios, posts. **Privadas (solo el dueño)**: votados +, votados −, ocultos, guardados (para visitantes no se muestran y dan 404).
- **Overview** muestra dos secciones (posts y comentarios recientes) con "ver todos »" a las pestañas completas; el resto pagina con el pager numerado.
- **Guardar/ocultar** se ofrece en el detalle del post y en cada fila del feed (`.link-btn`); ocultar saca el post de feeds, boards y búsqueda para ese usuario; en las pestañas ocultos/guardados el botón deshace y remueve la fila.

## 5. Interacción

| Acción | Request | Respuesta |
|---|---|---|
| Votar post | `POST /posts/{id}/vote?dir=up\|down` (HTMX) | partial `vote` |
| Votar comentario | `POST /comments/{id}/vote?dir=up\|down` (HTMX) | partial `comment_vote` |
| Guardar / ocultar | `POST /posts/{id}/save`, `POST /posts/{id}/hide` (HTMX) | partial `save_button`/`hide_button`; vacío si el target es la fila |
| Seguir usuario/comunidad | `POST /u/{username}/follow`, `POST /c/{slug}/follow` | partials |
| Crear comunidad | `POST /comunidades` (`name`, `description`) | 303 a `/c/{slug}`; 422 con el form en `/comunidades` |
| Publicar post | `POST /posts` (con `community_id` válido) | 303: cortos a `/c/{slug}`, largos a `/posts/{id}`; sin comunidad → 422 |
| Comentar | `POST /posts/{id}/comments` (con `parent_id` y `csrf`) | 303 al hilo |
| Cambiar tema | `POST /settings` (`tema=azul\|yotsuba\|verde\|morado\|burichan\|rojo\|rosa\|gris\|cafe\|naranja`, `theme=auto\|claro\|oscuro`) | 303 a `/settings` (cookies `cdc_tema`/`cdc_theme`) |
| Paginar | `GET /?tab=…&pagina=N`, `GET /c/{slug}?pagina=N`, `GET /u/{u}?tab=…&pagina=N`, `GET /buscar?q=…&pagina=N` | página completa numerada |

## 6. Datos

- `users.last_seen` — presencia; online = `last_seen >= now-300`; se actualiza con throttle de 60 s.
- `posts.last_comment_at` — bump; índice `idx_posts_bump(last_comment_at DESC, id DESC)`.
- `comments.parent_id` — árbol de respuestas; `comments.points` — puntos denormalizados; `idx_comments_author(author_id, created_at DESC, id DESC)` sirve la pestaña de comentarios del perfil y su conteo.
- `comment_votes(comment_id, user_id, value)` — PK compuesta; cubre los votos por comentario sin índice extra (ADR-8).
- Karma de usuario = `SUM(posts.points)`; sin denormalizar.
- `/tops` del período: los rankings salen de `votes.created_at` y `saved_posts.created_at` dentro de la ventana (24 h / 7 d / 30 d); `todo` usa `posts.points` y `SUM` históricos. Los favoritos son un **agregado anónimo** (cuántas veces se guardó, nunca quién) — ADR-17.
- `communities.slug` se genera del nombre (minúsculas, sin acentos, `[a-z0-9-]`, ≤ 40) y los duplicados llevan sufijo `-2`, `-3`, …; solo se crean desde `POST /comunidades` con sesión, CSRF y rate limit — ADR-18.
- Cookie `cdc_recent` — últimos 5 posts visitados (ADR-10), para el bloque "último visitado"; `HttpOnly`, 30 días, sin firmar (los IDs se validan contra la base).
- `saved_posts` y `hidden_posts` — PK compuesta `(user_id, post_id)` y `created_at`; guardados/ocultos por usuario (ADR-11). Ocultar filtra feeds, boards y búsqueda.

## 7. Accesibilidad y contraste

- Texto principal `#000` sobre `#EFF6FF`/`#DBEAFE`: AA/AAA.
- Links azules `#2563EB` sobre `#EFF6FF`: AA; sobre bloques `#DBEAFE` se usa el tono hover `#1D4ED8` (AA).
- El greentext oliva es decorativo; el contenido sigue siendo legible como texto.
- Foco visible heredado (`outline`), botones con `aria-label`, votos con `aria-pressed`, pager con `aria-current`.
