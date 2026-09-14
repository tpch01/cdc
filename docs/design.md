# Diseño de cdc — "tablón"

Híbrido: **Taringa** (listas densas, puntos, tops, estadísticas) + **Reddit** (votos, hilos anidados, karma, comunidades) + **estética 4chan viejo** (Yotsuba: fondo crema, bloques melocotón, tipografía chica, links azules, números de post, quotelinks, greentext).

Este documento es la fuente de verdad visual y de interacción. Si algo no está acá, se define acá antes de programarlo.

## 1. Tokens

| Token | Valor | Uso |
|---|---|---|
| `--color-fondo` | `#FFFFEE` | fondo de página |
| `--color-bloque` | `#F0E0D6` | bloques de post/respuesta |
| `--color-bloque-hover` | `#F7E7DE` | hover de filas |
| `--color-borde` | `#D9BFB7` | bordes de 1px |
| `--color-titulo` | `#800000` | títulos, logo, headers |
| `--color-link` | `#0000EE` | links |
| `--color-visitado` | `#551A8B` | links visitados |
| `--color-link-hover` | `#FF0000` | hover de links |
| `--color-nombre` | `#117743` | nombres de usuario (rango base) |
| `--color-greentext` | `#789922` | líneas que empiezan con `>` |
| `--color-alerta` | `#AF0A0F` | errores y puntos negativos |
| `--color-tinta` | `#000000` | texto |

Sin sombras, sin border-radius, bordes de 1px. Tipografía base 13px/1.35 (`Verdana, Geneva, Tahoma, sans-serif`); metadatos y números en mono 11px.

**Rangos** (derivados del karma, `SUM(posts.points)`):

| Rango | Karma | Color |
|---|---|---|
| Novato | 0–9 | `#117743` |
| Aprendiz | 10–99 | `#117743` |
| Colaborador | 100–499 | `#0B5FA5` |
| Veterano | 500–1999 | `#AF0A0F` |
| Leyenda | 2000+ | `#800000` |

## 2. Componentes

| Clase | Descripción |
|---|---|
| `.site-header` | barra superior **sticky**: logo, nav por secciones, buscador, publicar, usuario |
| `.nav-link` | sección del header; `[aria-current=page]` marca la activa |
| `.post-titlebar` | franja bordó con título, para cajas de login/registro |
| `.post` | bloque melocotón con borde: OP del hilo |
| `.post-head` | nombre (color por rango), timestamp, `No.`, votos, responder |
| `.post-body` | contenido con thumb a la izquierda |
| `.reply` | respuesta; `.reply .reply` acumula indentación y línea guía |
| `.quote-link` | `>>123` linkificado, azul |
| `.greentext` | línea `>…` en oliva |
| `.thumb` | portada generada, borde 1px |
| `.pts` | puntos como número |
| `.vote` | botones compactos `▲ n ▼` (solo en hilos) |
| `.row` | fila densa del feed: thumb, título, meta, puntos/comentarios |
| `.thread-row` | fila de board: OP + últimas respuestas y `R: n` |
| `.catalog-grid` / `.catalog-item` | catálogo de portadas |
| `.rank-row` | fila numerada de `/tops` |
| `.pager` | `[1][2][3]…[N] [siguiente »]` |
| `.tabs` / `.tab` / `.tab-active` | navegación por pestañas (feed y perfil), activa en bordó |
| `.link-btn` | acción chica con aspecto de link (guardar, ocultar, quitar, mostrar) |
| `.sidebar-card` | bloque de rail; con `<details><summary>` se pliega solo (sin JS) |
| `.field`, `.btn`, `.badge` | formularios y etiquetas |

## 3. Reglas de contenido

- Los cuerpos se **escapan primero** y después se decoran: greentext por línea y linkificado de `>>123` (solo dígitos). Nunca se inyecta HTML del usuario.
- Los `>>123` apuntan a `#c{id}` del mismo hilo; si el comentario no está en la página, se resuelve navegando.
- El formulario de respuesta acepta `?quote=123` y precarga `>>123` en el textarea (sin JS).

## 4. Wireframes

### Header y footer

```
┌──────────────────────────────────────────────────────────────────────┐
│ cdc.  Posts Comunidades Tops   [buscar…________]   [+ publicar] @yo  │ ← sticky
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
│ [perfil][publicar]│  ▣ Otro título                    4 pts    │ 1 @user  12pts │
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
TOPS                              [Posts] [Usuarios]
 1  Título del post             #board   11341 pts
 2  Otro título                  #humor    6739 pts
```

### `/comunidades`

```
#tecnologia    Gadgets, hardware y futuro.    posts: 42 · miembros: 8   [+ seguir]
#programacion  Código, bugs y café.           posts: 31 · miembros: 5   [✓ siguiendo]
```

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
| Publicar post | `POST /posts` | 303: cortos a `/`, largos a `/posts/{id}` |
| Comentar | `POST /posts/{id}/comments` (con `parent_id` y `csrf`) | 303 al hilo |
| Paginar | `GET /?tab=…&pagina=N`, `GET /c/{slug}?pagina=N`, `GET /u/{u}?tab=…&pagina=N` | página completa numerada |

## 6. Datos

- `users.last_seen` — presencia; online = `last_seen >= now-300`; se actualiza con throttle de 60 s.
- `posts.last_comment_at` — bump; índice `idx_posts_bump(last_comment_at DESC, id DESC)`.
- `comments.parent_id` — árbol de respuestas; `comments.points` — puntos denormalizados.
- `comment_votes(comment_id, user_id, value)` — PK compuesta e `idx_comment_votes_user`.
- Karma de usuario = `SUM(posts.points)`; sin denormalizar.
- Cookie `cdc_recent` — últimos 5 posts visitados (ADR-10), para el bloque "último visitado"; `HttpOnly`, 30 días, sin firmar (los IDs se validan contra la base).
- `saved_posts` y `hidden_posts` — PK compuesta `(user_id, post_id)` y `created_at`; guardados/ocultos por usuario (ADR-11). Ocultar filtra feeds, boards y búsqueda.

## 7. Accesibilidad y contraste

- Texto principal `#000` sobre `#FFFFEE`/`#F0E0D6`: AA/AAA.
- Links azules `#0000EE` sobre fondos claros: AA.
- El greentext oliva es decorativo; el contenido sigue siendo legible como texto.
- Foco visible heredado (`outline`), botones con `aria-label`, votos con `aria-pressed`, pager con `aria-current`.
