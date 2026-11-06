# Diseño de cdc — "tablón"

Híbrido: **Taringa** (listas densas, puntos, tops, estadísticas) + **Reddit** (votos, comentarios anidados, puntos, comunidades) + **piel retro 4chan** (tipografía chica, links azules, números de post, quotelinks, greentext) con **paleta azul moderna** (fondo azul claro, acentos `#2563EB`).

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
| paleta (color del sitio) | tema (queda en cookies y clases `.tema-*`) |
| modo (auto/claro/oscuro) | theme |

Las acciones conservan su verbo natural: *responder*, *votar*, *seguir*, *guardar*, `ocultar`, *publicar*. El botón **Responder** y la cita `>>123` son verbos y no cambian aunque el bloque se llame "comentarios".

## 1. Tokens

| Token | Valor | Uso |
|---|---|---|
| `--color-fondo` | `#EFF6FF` | fondo de página |
| `--color-bloque` | `#DBEAFE` | bloques de post/comentario |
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

Sin sombras, sin border-radius, bordes de 1px. Tipografía base 13px/1.35 (`Verdana, Geneva, Tahoma, sans-serif`); metadatos y números en mono 11px. La regla vale para el diseño base: los temas con piel (`aqua`, `aluminio`, `luna`, `aero`, `noventa`, `frutiger`, `cromo`) la sustituyen a propósito dentro de su propio scope (ADR-36, ADR-37).

### Paletas y modo oscuro

Las paletas se definen como overrides de los tokens: `.tema-{id}` en `<html>` cambia la paleta clara, y `.tema-{id}.dark` aplica el modo oscuro **del mismo tema** (por especificidad CSS gana sobre el `.dark` base de `azul`). Ambos los gestiona `theme.js` según `data-tema` y `data-theme` del `<html>`.

**Temas** (cookie `cdc_tema`): cada uno tiene nombre, linaje y una paleta elegida a mano (no escalas de color genéricas), y puede además cambiar la tipografía del cuerpo (ADR-34).

| Tema | Concepto | Tipografía | Tokens clave (claro) |
|---|---|---|---|
| `azul` (default) | la marca del sitio | sans | los de `@theme` arriba |
| `yotsuba` | clásico crema de 4chan | sans | fondo `#FFFFEE`, bloque `#F0E0D6`, título `#800000`, link `#0000EE` |
| `burichan` | periwinkle de imageboard | sans | fondo `#D6DAF0`, bloque `#E4E7F5`, título `#0F0C5A` |
| `futaba` | rosa de 2chan | sans | fondo `#FFF0F5`, bloque `#F9D8E3`, título `#CC1105` |
| `aqua` | mac os x: escritorio azul, pinstripes neutros, gel y pie a juego | Lucida Grande | fondo `#B9D7EE`, bloque `#FFFFFF`, título `#0B4F8A` |
| `aluminio` | panther/leopard: metal cepillado en el chrome, paneles blancos y botones con esquinas suaves | Lucida Grande | fondo `#C9CED4`, bloque `#ECEDEF`, título `#2C2C2E` |
| `luna` | windows xp: fondo crema, barra azul suave y controles beige | Tahoma | fondo `#ECE9D8`, bloque `#FFFFFF`, título `#003C8F` |
| `aero` | vista/7: vidrio ahumado, aurora verde y brillo | Segoe UI | fondo `#BFE8DF`, bloque `#F7FBFE`, título `#0B4F7A` |
| `noventa` | windows 9x: escritorio teal, ventana gris y biseles | MS Sans Serif | fondo `#008080` (escritorio), bloque `#C0C0C0`, título `#000080` |
| `frutiger` | frutiger aero: vidrio, cielo y brillos de los 2000 | Segoe UI | fondo `#E3F4FD`, bloque `#F8FDFF`, título `#12658F` |
| `cromo` | y2k: metal pulido, biseles y filos plateados | Trebuchet MS | fondo `#C9CFD9`, bloque `#E9ECF2`, título `#1E2A6E` |

**Pieles** (ADR-36, ADR-37, ADR-39, ADR-40, ADR-41, ADR-42, ADR-43, ADR-44, ADR-45): los temas de sistemas (`aqua`, `aluminio`, `luna`, `aero`, `noventa`) y los 2000s (`frutiger`, `cromo`) van más allá de los tokens. Definen variables propias (`--frutiger-*`, `--cromo-*`, `--aqua-*`, `--alu-*`, `--luna-*`, `--vista-*`, `--noventa-*`) y un bloque de reglas scopeadas a `.tema-{id}` que viste los componentes compartidos (header, barra de página, posts, botones, tabs, campos, sugerencias, portadas y muestras de `/settings`) con degradados, biseles, sombras y tipografía display. Los temas de sistemas suman estados `:active` y `:focus`, y una flecha de `select` con el acento de cada tema; no hay controles de ventana decorativos: la barra de página queda solo con título y meta (ADR-43). En `aqua` los botones son cápsulas de gel con brillo (`::after` con `color-dodge`) y el par azul/gris de Aqua, los pinstripes y bordes del modo claro son neutros, el pie y las tabs comparten esos pinstripes y los paneles son blancos planos; en `aluminio` el metal cepillado queda en header, fondo y pie, los paneles, tabs y rails son blancos planos y los botones copian el gel de `aqua` con esquinas levemente redondeadas y gloss ovalado; en `luna` el logo y los botones son verdes estilo Inicio, la barra azul tiene brillo de plástico y los rails comparten el blanco de los posts; en `aero` el header y el pie son la taskbar de vidrio oscuro, el pie lleva botones translúcidos y los controles suman gloss sobre la aurora verde. No hay requests nuevos: las pieles son CSS puro salvo el metal de `aluminio`, que usa un SVG inline con `feTurbulence` embebido en el CSS (ADR-42); el modo oscuro cambia la piel redefiniendo las mismas variables en `.tema-{id}.dark`. En `aqua` y `aluminio` el oscuro conserva el mismo acabado que el claro (paneles planos, gel con gloss, chrome rayado o metalizado y pie a juego); en `aqua` las superficies y los pinstripes son grises oscuros, los botones no seleccionados son gel grafito y el seleccionado conserva el azul y el texto negro del claro. `aluminio` mantiene el metal y aplica el mismo par de botones. Solo cambia la paleta (ADR-44). El resto del catálogo mantiene el diseño plano. El formulario de `/settings` agrupa el catálogo por familia (`base`, `imageboards`, `sistemas`, `2000s`) para que 11 temas sigan siendo navegables.

**Modo oscuro** (cookie `cdc_theme` `auto`\|`claro`\|`oscuro`): cada tema define su modo oscuro en `.tema-{id}.dark` manteniendo la misma piel y su identidad (ej. yotsuba cálido, futaba ciruela, aqua agua profunda, aluminio grafito azulado, luna Royale Noir, aero ahumado, noventa alto contraste). La tabla de abajo muestra el base `azul`:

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

Preferencias del usuario en cookies `cdc_tema` (tema) y `cdc_theme` (modo), editables en `/settings`, donde cada tema se elige por nombre y concepto y muestra una muestra de cuatro colores (fondo, bloque, título, link) que hereda el contorno de su piel. `auto` sigue `prefers-color-scheme` con escucha en vivo. Cada tema tiene su propio modo oscuro. Covers e identicons (SVG) mantienen su fondo claro por diseño.

`/settings` también guarda las preferencias de presentación y lectura del dispositivo (ADR-27; alcance y semántica en ADR-35), todas en cookies con default en código: **densidad** (`cdc_densidad` comoda/compacta; aprieta posts, comentarios, filas, grillas, rankings y rails, no la navegación), **ancho** (`cdc_ancho` fijo/fluido; el tablón usa todo el ancho, los documentos conservan su medida de lectura), **tamaño de texto** (`cdc_fuente` 12/13/15; mueve `--texto-escala`, que multiplica el cuerpo y las utilidades `text-*` sin hacer zoom al layout), **links subrayados** (`cdc_links`), **portadas y avatares** (`cdc_imagenes`), **rails** (`cdc_rails`), **"último visitado"** (`cdc_historial`; apagado no registra ni conserva la cookie `cdc_recent`), **tab inicial del feed** (`cdc_tab` recientes/destacados/activos/siguiendo), **cita al responder** (`cdc_cita`) y **posts por página** (`cdc_por_pagina` 20/30/50). Con sesión, el panel suma cuenta, avisos y privacidad (tabla `user_prefs`).

**Rangos** (derivados de los puntos, `SUM(posts.points)`):

| Rango | Puntos | Color |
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
| `.page-head` | cabecera del tablón: título, meta, acciones y tabs, una sola forma para todas las vistas |
| `.post-titlebar` | franja azul con título, para cajas de login/registro |
| `.post` | bloque del OP: borde, fondo de bloque y padding |
| `.post-head` | cabecera del detalle: portada, `#comunidad` en negrita y el tiempo relativo (con la fecha exacta en el `title`) |
| `.post-community` | `#comunidad` del detalle, en negrita |
| `.post-title` | título del post largo |
| `.post-body` | cuerpo del post |
| `.post-actions` | al pie: votos, guardar, responder y moderación |
| `.comment` | comentario; `.comment .comment` acumula indentación y línea guía |
| `.quote-link` | `>>123` linkificado, azul |
| `.greentext` | línea `>…` en oliva |
| `.thumb` | portada generada, borde 1px |
| `.pts` | puntos como número |
| `.vote-btn` / `.vote-btn-on` | botones compactos `▲ n ▼` para posts y comentarios |
| `.row` | fila densa del feed: thumb, `#comunidad`, tiempo, título y acciones (votos, comentarios, guardar) |
| `.community-post` | fila de comunidad: post + últimos comentarios |
| `.catalog-grid` / `.catalog-item` | catálogo de portadas |
| `.community-grid` / `.community-card` | grilla de comunidades: nombre, visitas de la semana, descripción y seguir |
| `.rank-row` | fila numerada de `/popular` |
| `.pager` | `[« anterior] [1][2]…[N] [siguiente »]` |
| `.tabs` / `.tab` / `.tab-active` | navegación por pestañas (feed, perfil, comunidad y popular), activa en azul |
| `.link-btn` | acción chica con aspecto de link (guardar, ocultar, quitar, mostrar) |
| `.sidebar-card` | bloque de rail; con `<details><summary>` se pliega solo (sin JS) |
| `.suggestions` | dropdown del buscador: se muestra con `:focus-within` y el contenido que llena htmx |
| `.field`, `.select`, `.btn` | formularios, selectores y botones |

### Layouts

Cada página elige uno de tres esqueletos (`Page.Layout`, aplicado en `base.html`):

| Layout | Estructura | Páginas |
|---|---|---|
| `tablon` | rail tuyo + main + rail del sitio | feed, comunidad, post, `/comunidades`, `/popular`, perfil, buscar, notificaciones, mensajes, ajustes |
| `documento` | columna centrada (`max-w-3xl`), sin rails; para anónimos cierra con el card de la invitación | bienvenida, faq, reglas, soporte, acerca, legal, noticias, blog |
| `auth` | sin rails, con aside propio | login, registro, errores |

El main tiene el mismo ancho en todas las vistas del tablón y los rails caen después del contenido en mobile. `TestPageLayouts` verifica que cada página siga en su layout.

## 3. Reglas de contenido

- Los cuerpos se **escapan primero** y después se decoran: greentext por línea y linkificado de `>>123` (solo dígitos). Nunca se inyecta HTML del usuario.
- Los `>>123` apuntan a `#c{id}` del mismo post; en vistas sin el post completo (perfil) usan `bodyIn` y apuntan a `/posts/{id}#c{id}`.
- El formulario de comentario acepta `?reply=123` y precarga `>>123` en el textarea (sin JS).
- Un post editado muestra `editado` junto al tiempo relativo del detalle; los votos y comentarios existentes no cambian.

## 4. Wireframes

### Header y footer

```
┌──────────────────────────────────────────────────────────────────────┐
│ cdc.  Posts Comunidades Popular  [buscar…___] [ajustes] [🔔 3] [✉ 1]   │ ← sticky
├──────────────────────────────────────────────────────────────────────┤
│ …                                                                    │
├──────────────────────────────────────────────────────────────────────┤
│ noticias · blog · faq · reglas · soporte · publicidad · prensa       │
│ bienvenida · acerca · comentarios · legal · contacto  © 2026 cdc     │
└──────────────────────────────────────────────────────────────────────┘
```

### Feed (`/`)

```
┌ tu perfil ────────┐  posts · lo último de todas las comunidades ┌ estadísticas ──┐
│ ▣ @user           │  [recientes] destacados activos siguiendo    │ miembros/posts │
│   Novato · 12 pts │  ─────────────────────────────────────────   ├ top usuarios ──┤
│ [perfil]           │  ▣ Título del post        12 puntos · 3 com │ 1 @user  12pts │
├ siguiendo ────────┤    #comunidad · hace 2 horas                │ … ver popular  │
│ @a @b …           │  ▣ Otro título                  4 puntos    ├ comunidades ───┤
├ mis comunidades ──┤    #comunidad · hace 4 horas                │ #arte #humor   │
│ #arte #humor      │  …                                         │ ver todas »    │
└───────────────────┘                                             ├ último visitado│
                                                                  │ Título…        │
                                                                  └────────────────┘
                                                                  [1] [2] [3] … »
```

- **Rail izquierdo = tú** (logueado): tarjeta con perfil, **mi perfil** y **salir**, después siguiendo, mis comunidades y sugerencias. Anónimo: tarjeta "únete a cdc" (también al pie de las páginas documento).
- **Rail derecho = el sitio**: estadísticas, top usuarios, comunidades (top 8 por actividad) y **último visitado** (cookie de los últimos 5 posts).
- Tabs del feed: **recientes · destacados · activos** (+ siguiendo con sesión). `activos` ordena por último comentario (bump).
- Bloques plegables con `<details open>`; listas capadas. En mobile los rails caen después del contenido (primero el del sitio, después el tuyo).

### Login / registro

```
┌─ cdc. — ingresar ──────────────┐   ┌ qué podés hacer ─┐
│ usuario    [_______________]   │   │ publicar · votar  │
│ contraseña [_______________]   │   │ comentar · citar  │
│ [ entrar ]                     │   ├ la comunidad ─────┤
└────────────────────────────────┘   │ miembros / online │
¿No tenés cuenta? registrate         ├ cdc. ─────────────┤
                                     │ sin trackers      │
                                     └───────────────────┘
```

### Comunidad (`/c/{slug}`)

```
#programacion         12 posts                    [Lista] [Catálogo] [+ seguir]
──────────────────────────────────────────────────────────────────────
 ▣ Título del post                                    hace 5 minutos · 12 comentarios
   @autor · No.15 · hace 2 horas
   └ >>16 @otro: comentario más reciente…
   └ >>17 @otra: …
```

Catálogo: grilla de portadas con título y `n comentarios` debajo.

### Post (`/posts/{id}`)

```
No.15  @autor  #comunidad  14/09/26(Sun)12:36:15   ▲12 ▼   [Responder] [Editar]   ← solo el autor
▣ contenido del post…
  > línea de greentext
  >>16

  ┌ No.16  @otro  ▲3 ▼
  │ >>15 texto del comentario…
  │   ┌ No.17  @otra  ▲0 ▼
  │   └ comentario anidado…
```

### `/popular`

```
POPULAR                                       [recientes] [más puntos]    ┌ estadísticas ──┐
──────────────────────────────────────────────────────────────           │ miembros/posts │
 1  Título del post              #comunidad    hace 2 horas    12 puntos  ├ top usuarios ──┤
 2  …                           #comunidad    hace 5 horas     8 puntos  │ 1 @user  12pts │
 …                                                                       ├ comunidades ───┤
                                                               [1] [2] » │ #arte #humor   │
                                                                         ├ último visitado│
                                                                         │ Título…        │
                                                                         └────────────────┘
```

Cuatro tabs que ordenan la misma lista de posts, con pager numerado de 20 y el rail del sitio a la derecha:

- **recientes**: por fecha de creación.
- **más puntos**: por `posts.points` (solo posts votados).
- **destacados**: por puntos entre los posts creados en la última semana.
- **mejores**: por cantidad de comentarios.

El número de puesto sigue en la segunda página (21, 22, …). `/tops` redirige a `/popular`.

### `/comunidades`

```
COMUNIDADES                   4 comunidades                          ┌ estadísticas ──┐
──────────────────────────────────────────────────────────           │ miembros/posts │
[todos] [popular] [recomendadas]                        [crear ▾]    ├ top usuarios ──┤
┌ #Arte          [+ unirse] ┐  ┌ #Música        [+ unirse] ┐          ├ comunidades ───┤
│ 3 visitas esta semana     │  │ 0 visitas esta semana    │          │ #arte #humor   │
│ Píxeles, pinceles y …     │  │ Discos, vinilos y ruido  │          ├ último visitado│
│ posts: 1 · miembros: 1    │  │ posts: 1 · miembros: 3   │          │ Título…        │
└───────────────────────────┘  └──────────────────────────┘          └────────────────┘
```

- Grilla de tarjetas con **nombre**, **visitas de la última semana**, descripción, botón **+ unirse** y una línea con posts/miembros, con pager numerado (el total de la cabecera es el de la tab).
- Tres vistas con tabs: **todos** (alfabético), **popular** (más visitas de la semana) y **recomendadas** (último comentario; las comunidades sin posts quedan afuera).
- **crear comunidad** vive en un `details` de la cabecera, que se abre solo con el form cuando hay un error de validación (solo con sesión; los anónimos entran desde el rail).
- Las visitas son un contador agregado por día (`community_visits`), sin cookies ni datos de usuario: una vista de `/c/{slug}` suma una visita del día.

### Notificaciones (`/notificaciones`)

```
NOTIFICACIONES                                        ┌ estadísticas ──┐
────────────────────────────────────────────────      │ miembros/posts │
 ▣ @tecla votó tu post  Índices y WAL: lo que aprendí ├ top usuarios ──┤
 ▣ @gato comentó tu post  Dormí 18 horas…        hace 2 horas        ├ comunidades ───┤
 ▣ @retro te empezó a seguir                                        └────────────────┘
```

- Solo para sesión iniciada (un anónimo va a `/login`).
- Los avisos se generan en las mismas transacciones que el voto a favor, el comentario nuevo (al autor del post y, si es respuesta, al autor del comentario) y el follow; nunca para uno mismo. Abrir la página los marca leídos y el badge del header (contador de no leídos) desaparece. Cada tipo se puede silenciar desde `/settings` (`user_prefs`, ADR-27).

### Mensajes (`/mensajes` y `/mensajes/{username}`)

```
MENSAJES                                              ┌ estadísticas ──┐
────────────────────────────────────────────────      │ miembros/posts │
 ▣ @beto  [2 sin leer]  che, mirá el post nuevo…      ├ top usuarios ──┤
 ▣ @ana                 gracias por la data            └────────────────┘

@beto · 12 puntos                                            [ver perfil]
──────────────────────────────────────────────────────────────────────
 vos · hace 5 minutos
 che, mirá el post nuevo…

 @beto · hace 2 minutos
 ahí lo leí, está bueno

 [ escribir mensaje…__________________________ ]              [enviar]
```

- Solo para sesión iniciada (un anónimo va a `/login`); no hay auto-mensajes.
- La bandeja lista una fila por interlocutor con el último mensaje y los no leídos, con pager numerado; abrir la conversación los marca leídos y el badge del header se actualiza.
- La conversación pagina los mensajes (20) y se leen del más viejo al más nuevo; el composer acepta hasta 1.000 caracteres y tiene rate limit.
- `who_can_message` de la contraparte decide si el composer aparece o queda el aviso con el motivo; el POST bloqueado responde 403 (ADR-27). Un bloqueo en cualquier dirección corta los mensajes igual que `nadie` (ADR-29).

### Ajustes (`/settings`)

```
AJUSTES                                                      ┌ estadísticas ──┐
[apariencia] [lectura] [cuenta] [avisos] [privacidad]        │ miembros/posts │
────────────────────────────────────────────────────────     ├ top usuarios ──┤
 apariencia: paleta · modo · densidad · ancho · texto          ├ comunidades ───┤
             links subrayados · imágenes · rails               ├ último visitado│
 lectura:    tab inicial del feed · posts por página 20/30/50  └────────────────┘
             cita >> al responder · "último visitado"
             [guardar]  (+ limpiar último visitado)
 cuenta:     bio · contraseña · descargar datos · borrar cuenta
 avisos:     toggles por tipo (votos, comentarios, seguidores)
 privacidad: quién puede mandarme mensajes · noindex · online · bloqueados
```

- Layout `tablón` como el resto de las páginas: rail del usuario a la izquierda y rail del sitio a la derecha (si la preferencia de rails está apagada, no se consultan ni se muestran).
- Las secciones viven en **tabs** (`?tab=apariencia|lectura|cuenta|avisos|privacidad`), con la activa en azul; una tab inexistente da 404 y las de cuenta piden sesión (un anónimo va a `/login`). Los anónimos solo ven `apariencia` y `lectura`.
- Cada tab es un `<form>` (o varios) que responde 303 a `/settings?tab=…` (o 422 con el error en la misma página); los valores se validan contra allowlist y caen al default si vienen manipulados. **Lo que no viaja en el POST no se toca**: así cada tab guarda solo sus preferencias.
- Las preferencias de presentación y lectura son del dispositivo (cookies); la cuenta, avisos y privacidad viven en la base (ADR-27).
- **Cuenta**: la bio es el `users.bio` que ya se muestra en el perfil; cambiar la contraseña sube `session_version` y cierra las demás sesiones (ADR-28), y el botón **cerrar las demás sesiones** hace lo mismo sin tocar la contraseña (ADR-35); borrar la cuenta pide escribir el usuario y elimina posts, comentarios, votos, follows, guardados, ocultos, avisos, mensajes y preferencias en una transacción, ajustando los puntos denormalizados; la descarga es un JSON con lo que escribió el usuario.
- **Avisos y privacidad**: los toggles por tipo de aviso filtran en `notify()` (sin fila, todo activado); `who_can_message` acepta `todos`, `seguidos` (solo a quienes el usuario sigue) y `nadie`, y la conversación muestra el motivo en lugar del composer cuando no se puede escribir; `profile_noindex` saca el perfil del sitemap y agrega `meta robots`; `hide_online` lo excluye del contador de online.
- **Bloqueados**: lista de las cuentas que bloqueé, con desbloquear; el bloqueo en sí se activa desde el perfil (ADR-29).

### Moderación (`/moderacion`)

```
MODERACIÓN                                          ┌ estadísticas ──┐
──────────────────────────────────────────────      │ miembros/posts │
 #12 @reporter reportó un post              hace 2 horas ├ top usuarios ──┤
 «post reportado»                                    └────────────────┘
 spam
 [borrar contenido] [descartar]
```

- Solo para admins (los define `CDC_ADMIN`, ADR-33); el resto ve 404 y el link del header aparece solo con el rol.
- Cada fila es un reporte pendiente con el objeto resuelto: **descartar** lo resuelve, **borrar contenido** lo elimina con su cascada (post o comentario).
- Cualquier usuario con sesión reporta desde el detalle del post o del comentario (`reportar` despliega un motivo opcional ≤ 200); no se puede reportar lo propio ni lo de un bloqueado, y repetir el reporte no duplica.
- El admin también ve `borrar` en posts y comentarios ajenos, y el contenido borrado por moderación se limpia de reportes.

### Perfil (`/u/{username}`)

```
[identicon] @user  Leyenda · 352 puntos
            bio · posts: 12 · comentarios: 40 · seguidores: 5 · siguiendo: 3 · en cdc desde 14/09/2026
            [+ seguir] [bloquear]
──────────────────────────────────────────────────────────────────────
[overview] [comentarios] [posts] [votados +] [votados −] [ocultos] [guardados]
──────────────────────────────────────────────────────────────────────
overview → posts:        ▣ fila de post…                     12 puntos · 3 com
           comentarios:  en #comunidad — título del post   3 puntos   [ver contexto]
```

- **Pestañas públicas**: overview, comentarios, posts. **Privadas (solo el dueño)**: votados +, votados −, ocultos, guardados (para visitantes no se muestran y dan 404).
- **Overview** muestra dos secciones (posts y comentarios recientes) con "ver todos »" a las pestañas completas; el resto pagina con el pager numerado.
- **Guardar/ocultar** se ofrece en el detalle del post y en cada fila del feed (`.link-btn`); ocultar saca el post de feeds, comunidades y búsqueda para ese usuario; en las pestañas ocultos/guardados el botón deshace y remueve la fila.
- **Editar/borrar** (ADR-32): el autor ve `Editar` en el detalle, que lleva a una página con el formulario y la zona de borrado (escribir `borrar` para confirmar). La edición conserva el tipo y marca `editado`; el borrado arrastra comentarios, votos, guardados, ocultos y avisos. Cualquier usuario con sesión puede **reportar** el post o un comentario (ADR-33).
- **Bloquear** (ADR-29) vive en el perfil, al lado de seguir: es mutuo (ninguno ve el contenido del otro), corta follows, avisos, mensajes, votos, guardados y comentarios, y se deshace desde "bloqueados" en `/settings`. El perfil y los posts de un bloqueado dan 404.

## 5. Interacción

| Acción | Request | Respuesta |
|---|---|---|
| Votar post | `POST /posts/{id}/vote?dir=up\|down` (HTMX) | partial `vote` |
| Votar comentario | `POST /comments/{id}/vote?dir=up\|down` (HTMX) | partial `comment_vote` |
| Guardar / ocultar | `POST /posts/{id}/save`, `POST /posts/{id}/hide` (HTMX) | partial `save_button`/`hide_button`; vacío si el target es la fila |
| Seguir usuario/comunidad | `POST /u/{username}/follow`, `POST /c/{slug}/follow` | partials |
| Crear comunidad | `POST /comunidades` (`name`, `description`) | 303 a `/c/{slug}`; 422 con el form en `/comunidades` |
| Publicar post | `POST /posts` (con `community_id` válido) | 303: cortos a `/c/{slug}`, largos a `/posts/{id}`; sin comunidad → 422 |
| Comentar | `POST /posts/{id}/comments` (con `parent_id` y `csrf`) | 303 al post |
| Editar post | `GET/POST /posts/{id}/edit` (solo el autor) | página de edición; 303 al post; 422 con el borrador |
| Borrar post | `POST /posts/{id}/delete` (`confirmar=borrar`) | 303 a `/c/{slug}`; cascada en transacción |
| Reportar | `POST /posts/{id}/report`, `POST /comments/{id}/report` (`motivo` ≤ 200) | 303 de vuelta al contenido |
| Moderar | `POST /moderacion/reportes/{id}/descartar\|borrar` (solo admin) | 303 a `/moderacion`; borrar usa la cascada |
| Guardar preferencias | `POST /settings` (paleta, modo y preferencias de lectura; cada una con su allowlist) | 303 a `/settings?tab=…` (cookies) — ADR-27; apagar `historial` borra `cdc_recent` — ADR-35 |
| Limpiar historial | `POST /settings/historial` | 303 a `/settings?tab=lectura`; borra `cdc_recent` |
| Guardar bio | `POST /settings/perfil` (`bio` ≤ 200) | 303 a `/settings?tab=cuenta`; 422 con el error |
| Cambiar contraseña | `POST /settings/password` (`actual`, `nueva`, `repetir`) | 303 a `/settings?tab=cuenta`; sube `session_version` (ADR-28) |
| Cerrar las demás sesiones | `POST /settings/sesiones` | 303 a `/settings?tab=cuenta`; sube `session_version` y re-firma la actual (ADR-35) |
| Borrar cuenta | `POST /settings/cuenta` (`confirmar` = usuario) | 303 a `/`; cascada en transacción y sesión cerrada |
| Descargar datos | `GET /settings/datos` | JSON como adjunto (`cdc-{usuario}.json`) |
| Guardar avisos | `POST /settings/avisos` (checkboxes por tipo) | 303 a `/settings?tab=…` (upsert en `user_prefs`) |
| Guardar privacidad | `POST /settings/privacidad` (`who_can_message`, `profile_noindex`, `hide_online`) | 303 a `/settings?tab=…` (upsert en `user_prefs`) |
| Bloquear / desbloquear | `POST /u/{username}/block` (HTMX desde el perfil; formulario desde `/settings`) | partial `block_button` o 303 a `/settings?tab=privacidad#bloqueados` — ADR-29 |
| Buscar al tipear | `GET /buscar/sugerencias?q=…` (HTMX, debounce 250 ms) | partial `suggestions`: hasta 5 usuarios + 5 posts + "ver todos"; cuerpo vacío si la query tiene menos de 2 caracteres |
| Paginar | `GET /?tab=…&pagina=N`, `GET /c/{slug}?pagina=N`, `GET /u/{u}?tab=…&pagina=N`, `GET /buscar?q=…&pagina=N` | página completa numerada |

**Parámetros inválidos:** los tabs de navegación pública (feed, `/popular`, `/comunidades`) caen a su default; los tabs privados del perfil y las secciones de cuenta de `/settings` que no corresponden dan 404; `?vista=` desconocida en una comunidad cae a Lista; una `?pagina=` fuera de rango da 404 en las listas paginadas.

**Después de entrar:** las páginas que piden sesión (`/mensajes`, `/notificaciones`, las secciones de cuenta, responder o seguir) mandan a `/login?next=…` y el login/registro vuelven ahí si el destino es una ruta interna; un `next` externo o protocol-relative se descarta.

## 6. Datos

- `users.last_seen` — presencia; online = `last_seen >= now-300`; se actualiza con throttle de 60 s.
- `posts.last_comment_at` — bump; índice `idx_posts_bump(last_comment_at DESC, id DESC)`.
- `comments.parent_id` — árbol de comentarios; `comments.points` — puntos denormalizados; `idx_comments_author(author_id, created_at DESC, id DESC)` sirve la pestaña de comentarios del perfil y su conteo.
- El detalle carga hasta 500 comentarios (los últimos) y avisa "mostrando los últimos N de M" si recortó; la indentación se acota a 8 niveles y las respuestas más profundas se muestran al mismo nivel (ADR-30).
- `comment_votes(comment_id, user_id, value)` — PK compuesta; cubre los votos por comentario sin índice extra (ADR-8).
- Puntos de usuario = `SUM(posts.points)`; sin denormalizar.
- `/popular` ordena los posts de cuatro formas: recientes (fecha), más puntos (`posts.points`, solo votados), destacados (puntos entre los creados en la última semana) y mejores (más comentarios) — ADR-21.
- `communities.slug` se genera del nombre (minúsculas, sin acentos, `[a-z0-9-]`, ≤ 40) y los duplicados llevan sufijo `-2`, `-3`, …; solo se crean desde `POST /comunidades` con sesión, CSRF y rate limit — ADR-18.
- Cookie `cdc_recent` — últimos 5 posts visitados (ADR-10), para el bloque "último visitado"; `HttpOnly`, 30 días, sin firmar (los IDs se validan contra la base). Se puede ocultar el bloque (`cdc_historial`) y limpiarlo desde `/settings`.
- Preferencias de presentación y lectura — cookies `cdc_densidad`, `cdc_ancho`, `cdc_fuente`, `cdc_links`, `cdc_imagenes`, `cdc_rails`, `cdc_historial`, `cdc_tab`, `cdc_cita` y `cdc_por_pagina`; `cdc_por_pagina` define el `LIMIT` de los listados (20/30/50) — ADR-27.
- `user_prefs` — avisos por tipo, `who_can_message`, `profile_noindex` y `hide_online`; sin fila rigen los defaults de la app (todo activado, todos pueden escribir, perfil indexable, presencia visible) — ADR-27.
- `blocks` — bloqueo mutuo entre dos usuarios; filtros `visiblePosts`/`visibleComments`/`visibleUsers` en los listados y 404 en perfil/post del bloqueado — ADR-29.
- `saved_posts` y `hidden_posts` — PK compuesta `(user_id, post_id)` y `created_at`; guardados/ocultos por usuario (ADR-11). Ocultar filtra feeds, comunidades y búsqueda.

## 7. Accesibilidad y contraste

- Texto principal `#000` sobre `#EFF6FF`/`#DBEAFE`: AA/AAA.
- Links azules `#2563EB` sobre `#EFF6FF`: AA; sobre bloques `#DBEAFE` se usa el tono hover `#1D4ED8` (AA).
- El greentext oliva es decorativo; el contenido sigue siendo legible como texto.
- Foco visible heredado (`outline`), botones con `aria-label`, votos con `aria-pressed`, pager con `aria-current`.
