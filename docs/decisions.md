# Decisiones de arquitectura (ADRs)

Cada ADR registra: contexto, decisión y consecuencias. Estado: **aceptada** salvo que se indique.

---

> Los ADR conservan el vocabulario de su momento (board, karma, favorito); el glosario vigente está en `docs/design.md`.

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

**Consecuencias:** Cero almacenamiento de sesiones; invalidar todas las sesiones de un usuario requiere subir su `session_version` (ADR-28) y, sin eso, rotar el secreto. El usuario se resuelve en cada request con un `SELECT` por PK (cubierto por `PRAGMA` e índice de PK). Alternativa futura: sesiones en BD si se necesita revocación selectiva.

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

**Decisión:** `GET /avatars/{username}` (acepta el sufijo `.svg`, que se ignora) genera un SVG 5×5 simétrico determinístico (SHA-256 del username → bits → celdas en paleta azul) con `Cache-Control: public, max-age=86400` y `ETag`.

**Consecuencias:** Cero bytes de imágenes almacenados; el mismo usuario siempre tiene el mismo avatar; el SVG se genera en ~microsegundos. Los identicons no cambian si el username es estable.

## ADR-8: Índices — el PK compuesto cubre `follows.follower_id`

**Estado:** aceptada

**Contexto:** Durante la verificación con EXPLAIN QUERY PLAN, el optimizador eligió el índice del PK compuesto `(follower_id, followee_id)` como covering index para el feed "siguiendo".

**Decisión:** Se eliminó `idx_follows_follower` por redundante. Solo `idx_follows_followee` (para contar seguidores por `followee_id`, que la PK no cubre como primer componente).

**Consecuencias:** Un índice menos que mantener; el test `TestFeedUsesIndexes` verifica que ninguna query del feed haga SCAN de tabla. Lección general: siempre validar con EXPLAIN QUERY PLAN antes de crear índices "de manual".

## ADR-9: Paginación numerada con OFFSET (reemplaza cursores)

**Estado:** aceptada

**Contexto:** La v1 paginaba por cursor (sin `OFFSET`) para mantener las páginas siguientes en O(log n). El rediseño "tablón" (`docs/design.md`) adopta la navegación numerada `[1][2][3]…[N]` de 4chan/Taringa, que necesita el total de páginas.

**Decisión:** Feed y boards paginan con `LIMIT 20 OFFSET (pagina-1)*20` más un `COUNT(*)` por tab/board; el pager muestra una ventana de páginas y una página fuera de rango responde 404. Los índices de orden (`idx_posts_created`, `idx_posts_popular`, `idx_posts_bump`, `idx_posts_comm`) se mantienen y `TestFeedUsesIndexes` valida los planes con EXPLAIN QUERY PLAN.

**Consecuencias:** Navegación familiar y direccionable por URL; `OFFSET` degrada en páginas profundas (O(offset)) y cada página suma una query de conteo. Aceptable a esta escala; si el volumen crece, se puede volver a keyset manteniendo la interfaz del pager.

## ADR-10: "Último visitado" con cookie (sin tabla)

**Estado:** aceptada

**Contexto:** El rail derecho (estilo Reddit) muestra los últimos posts visitados. Registrar vistas en la base implicaría una tabla y una escritura por lectura, y no cubriría a los usuarios anónimos.

**Decisión:** Al abrir un post, su ID se agrega al frente de la cookie `cdc_recent` (máximo 5, sin duplicados). El home resuelve los IDs contra la base y descarta los que ya no existen. La cookie es `HttpOnly`, `SameSite=Lax`, 30 días y `Secure` bajo TLS.

**Consecuencias:** Funciona para anónimos y logueados, sin migración ni JavaScript. La cookie no va firmada: manipularla solo cambia qué posts se listan (los IDs inexistentes se descartan), sin impacto de seguridad. Si se quisiera historial completo o sincronizado entre dispositivos, habría que pasar a una tabla para usuarios logueados.

## ADR-11: Guardados y ocultos como tablas propias; ocultar filtra listados

**Estado:** aceptada

**Contexto:** El perfil estilo Reddit necesita pestañas de guardados y ocultos, y "ocultar" debe sacar el post de los listados. No existía ninguna de las dos cosas.

**Decisión:** Tablas `saved_posts` y `hidden_posts` con PK compuesta `(user_id, post_id)` y `created_at`, más índices `(user_id, created_at DESC)` para listar ordenado. Las acciones son toggles (`POST /posts/{id}/save|hide`) con respuesta HTMX que depende del target: partial del botón, o vacío para remover la fila. Ocultar agrega `posts.id NOT IN (SELECT post_id FROM hidden_posts WHERE user_id = ?)` a feeds, boards y búsqueda. Las pestañas `upvoted/downvoted/hidden/saved` del perfil son privadas del dueño.

**Consecuencias:** El estado de guardado/oculto se resuelve por lote en `enrich` (2 queries extra solo con sesión). El filtrado con subconsulta usa el índice por `(user_id, post_id)` de la PK. El post oculto sigue accesible por URL y en tu perfil. Si en v2 se agregan "reportes" o "historial", conviene un modelo de interacciones unificado.

## ADR-12: Temas y modo oscuro por override de tokens + cookies

**Estado:** aceptada

**Contexto:** Se pidió modo oscuro con elección `auto/claro/oscuro` y luego múltiples temas de paleta. Toda la UI usa tokens CSS (`--color-*`) vía Tailwind v4, así que agregar variantes `dark:` por componente duplicaría el CSS sin necesidad.

**Decisión:** Cada paleta se define como un bloque `.tema-{id}` que sobreescribe los tokens (fondo, bloque, borde, título, link, etc.); `azul` es el default de `@theme` y no necesita clase propia. El modo oscuro es por tema: el bloque base `.dark` es el oscuro de `azul` y cada tema lo sobreescribe con `.tema-{id}.dark` (mayor especificidad), manteniendo su identidad de color. `theme.js` (sin `defer`, en `<head>`) lee `data-tema` y `data-theme` del `<html>`, agrega la clase `.tema-{id}` y alterna `.dark`; en `auto` sigue `prefers-color-scheme` con `matchMedia` en vivo. El server setea ambas desde las cookies `cdc_tema` (paleta) y `cdc_theme` (modo), y `POST /settings` valida los valores, setea las cookies (`HttpOnly`, `SameSite=Lax`, 1 año) y responde 303 (PRG).

**Consecuencias:** Cero migraciones ni tabla nueva; funciona para anónimos y logueados. `bg-white` y colores hardcodeados se mapearon a tokens/overrides `.dark`. Las cookies no van firmadas: manipularlas solo cambia la apariencia del navegador, sin impacto de seguridad. Agregar un tema nuevo requiere definir `.tema-{id}` y `.tema-{id}.dark` en el CSS y sumar el id a la lista `temas` de `settings.go`. Covers e identicons SVG mantienen su fondo claro por diseño. _(Actualización: el catálogo de paletas nombradas por color se reemplazó por temas con identidad en ADR-34.)_

## ADR-13: X-Forwarded-For solo con proxy confiable

**Estado:** aceptada

**Contexto:** El rate limit de login/registro identificaba al cliente por el primer salto de `X-Forwarded-For` sin verificar el origen del header: rotarlo esquivaba el límite y además inflaba el mapa de IPs del limitador.

**Decisión:** `CDC_TRUST_PROXY=1` habilita leer `X-Forwarded-For`; sin la variable se usa siempre `RemoteAddr`. El limitador acota su mapa (barrido y reset si supera 2048 entradas).

**Consecuencias:** Detrás de un reverse proxy hay que activar `CDC_TRUST_PROXY=1` o el límite verá la IP del proxy. Con la variable apagada, falsificar XFF no evita el límite.

## ADR-14: Datos demo solo con CDC_DEV=1

**Estado:** aceptada

**Contexto:** El seed corría en cada arranque con la base vacía, creando 6 cuentas con contraseña conocida (`admin`/`demo1234`) incluso en un deploy real.

**Decisión:** `db.Seed` solo se ejecuta con `CDC_DEV=1` (lo setean `make run` y `make dev`). En producción la base arranca vacía y sin usuarios.

**Consecuencias:** Un deploy real ya no queda con cuentas públicas. Para datos demo en Docker alcanza con `-e CDC_DEV=1`. El seed sigue siendo idempotente.

## ADR-15: Integridad referencial en la aplicación (sin FOREIGN KEY en v1)

**Estado:** aceptada

**Contexto:** El DDL documentado asumía constraints `REFERENCES`, pero los modelos GORM no declaran relaciones y AutoMigrate no emite FOREIGN KEY. Además, `PRAGMA foreign_keys` es por conexión y se reseteaba al reciclar la conexión del pool.

**Decisión:** v1 mantiene la integridad en la capa de aplicación (no hay borrado de entidades, solo de filas propias: votos, follows, guardados y ocultos). El pragma se fija en el DSN (`_pragma=foreign_keys(1)`) para que valga en cada conexión nueva, y `docs/database.md` documenta el esquema como diseño previsto, no como DDL efectivo. Declarar relaciones y constraints queda para cuando existan migraciones versionadas (ADR-5).

**Consecuencias:** Nada impide a nivel SQLite insertar filas huérfanas si un handler lo hiciera mal; los tests cubren los caminos actuales. Al adoptar migraciones se pueden agregar las constraints con rebuild de tablas.

## ADR-16: Publicar solo dentro de una comunidad

**Estado:** aceptada

**Contexto:** El composer vivía en el home y permitía publicar sin comunidad. El rediseño de rails lo movió a las páginas de board (donde la comunidad viene fija) y dejó caminos muertos: el selector "sin comunidad" de `composer.html`, `renderFeedError` mostrando el error en el feed sin formulario, y docs que seguían mostrando `[+ publicar]`.

**Decisión:** Todo post se publica dentro de una comunidad. `POST /posts` exige un `community_id` válido (422 si falta o no existe) y el composer solo se renderiza en `/c/{slug}`. Los cortos redirigen a `/c/{slug}`, los largos a `/posts/{id}`, y cualquier error de validación se muestra en el board con el composer a mano. Se eliminan `renderFeedError`, `FeedData.PostErr` y `Page.Communities`.

**Consecuencias:** Desaparece publicar cortos sin comunidad desde la UI (el feed general se arma con los posts de todos los boards, como en Reddit). Menos código muerto y un único camino de error. Si en v2 se quiere publicar "suelto", hay que reintroducir el composer con selector y actualizar este ADR.

## ADR-17: Tops por período y favoritos agregados

**Estado:** aceptada

**Contexto:** `/tops` solo mostraba posts y usuarios por puntos históricos. Se pidió un top de 20 posts más votados, 20 favoritos, categorías con más posts y clasificar todo según el período (día/semana/mes). Los puntos viven denormalizados en `posts.points` (ADR-4), que no tiene historial: no alcanza para un top "de la semana".

**Decisión:** Selector `?periodo=dia|semana|mes|todo` con ventanas móviles (24 h, 7 d, 30 d) y `todo` por defecto. En el período: los posts se rankean por `SUM(votes.value)` con `votes.created_at` dentro de la ventana (índice nuevo `idx_votes_created(created_at DESC, post_id, value)`), los favoritos por cantidad de `saved_posts` de la ventana (`idx_saved_created`), las categorías por `COUNT(posts)` creados en la ventana y los usuarios por votos a sus posts. `todo` conserva `posts.points` con `idx_posts_popular` y el karma histórico. Los favoritos son un agregado anónimo: se muestra cuántas veces se guardó, nunca quién (los guardados individuales siguen siendo privados, ADR-11). Los rankings filtran los posts ocultos del usuario y solo incluyen puntajes positivos.

**Consecuencias:** Un post viejo puede entrar al top del día si lo votan hoy, que es la semántica esperada de un "top del período"; a cambio, los rankings ya no coinciden con `posts.points` (que es histórico). `votes.created_at` es la fecha del voto original: cambiar un voto no la actualiza. El `GROUP BY` ordena en memoria (TEMP B-TREE) acotado a la ventana; `TestTopsUsesIndexes` verifica con EXPLAIN QUERY PLAN que las ventanas usen los índices nuevos y que `todo` siga usando el de puntos. Si el volumen crece, la evolución natural es un rollup periódico (tabla de tops por ventana).

## ADR-18: Creación de comunidades con slug automático

**Estado:** aceptada

**Contexto:** Las comunidades solo nacían del seed; no había forma de que un usuario creara una. El slug es la URL pública (`/c/{slug}`), así que había que decidir quién lo elige y cómo se evitan colisiones y spam.

**Decisión:** `POST /comunidades` (solo con sesión) con `name` (3–60) y `description` (≤ 200). El slug se genera del nombre: minúsculas, acentos plegados a ASCII, `[a-z0-9-]`, guiones colapsados, ≤ 40 bytes. Si ya existe se agrega sufijo `-2`, `-3`, … y el chequeo + alta corren en una transacción (la PK/índice único de `slug` es la red de seguridad). La ruta suma su propio rate limit por IP (5/hora, separado del de login) y el CSRF del middleware. Éxito → 303 a `/c/{slug}`; error → 422 re-renderizando `/comunidades` con el mensaje y los valores ingresados.

**Consecuencias:** Cualquiera con cuenta puede crear comunidades (el sitio es abierto, como los boards de 4chan), sin roles ni dueños: no hay edición, borrado ni moderación, que quedan para v2. El sufijo automático evita colisiones sin interrumpir al usuario, pero puede generar slugs "-2" difíciles de adivinar; si molesta, se puede pasar a un error de "nombre ya en uso" sin migración de datos.


## ADR-19: Tres layouts, una cabecera y un vocabulario

**Estado:** aceptada

**Contexto:** Cada página definía su esqueleto (con o sin rail del sitio, con o sin rail del usuario) y su cabecera (título pelado, caja con borde o tarjeta), y la copia mezclaba board/comunidad/categoría, post/tema/hilo, comentario/respuesta, guardados/favoritos y puntos/karma. El ancho del main cambiaba al navegar, el rail del usuario aparecía junto a páginas de texto y `/c/{slug}` consultaba el rail del sitio para descartarlo en el render (queries muertas).

**Decisión:** `Page.Layout` elige uno de tres esqueletos en `base.html`: `tablon` (rail del usuario + main + rail del sitio) para feed, comunidad, post, `/comunidades`, `/popular`, perfil, buscar, notificaciones, mensajes y ajustes; `documento` (columna centrada sin rails) para las páginas de información; `auth` (sin rails, con aside propio) para login, registro y errores. _(Actualización: `/tops` pasó a `/popular` por ADR-21 y ajustes se sumó al tablón con ADR-27.)_ La cabecera de las vistas del tablón es el componente `.page-head` (título, meta, acciones y tabs) y las vistas conmutables usan `.tabs` con `aria-current`. El vocabulario de la UI es comunidad/post/comentario/guardados/puntos; el código usa `handle<Page>` / `handle<Recurso><Acción>` con el glosario en `docs/design.md`, y `TestPageLayouts` + `TestUIVocabulary` cuidan layout y copia.

**Consecuencias:** El main tiene el mismo ancho en todas las vistas del tablón y cada rail tiene un trabajo asignado (izquierda: tú; derecha: el sitio), a costa de que perfil y buscar paguen las queries del rail del sitio (stats, top usuarios, comunidades y último visitado). Las páginas de información dejan de mostrar el rail del usuario. Cambiar una página de layout es una línea (`p.Layout = …`) y el test avisa si se olvida. Los sinónimos prohibidos fallan en `TestUIVocabulary`, así que el vocabulario deja de derivar.

## ADR-20: `/comunidades` partida en directorio y actividad

**Estado:** aceptada

**Contexto:** La página hacía de tres cosas a la vez: formulario de creación, últimos posts y últimos comentarios (10 filas cada uno) y el directorio completo. El directorio —que es la razón de ser de la página— quedaba enterrado abajo, y el rail repetía lo mismo (destacadas, recientes y otra vez comunidades). Además cada request cargaba las seis listas aunque el visitante solo mirara el directorio.

**Decisión:** Dos vistas con tabs (`?tab=directorio` por defecto y `?tab=actividad`), con el mismo `.page-head` + `.tabs` que el feed, el perfil y `/tops`. El directorio trae crear comunidad y el listado completo con posts, miembros y seguir; la actividad trae últimos posts y últimos comentarios. `renderCommunities` carga solo lo de la vista: destacadas/recientes y el rail del sitio van en ambas, pero la actividad no consulta directorio, contadores de miembros ni follows, y el directorio no consulta actividad. El formulario de creación (y su re-render 422) siguen en el directorio.

**Consecuencias:** El directorio pasa a ser lo primero que se ve y se ahorran queries por request en la vista de actividad. `?tab=` inválido cae en directorio, así que los enlaces viejos a `/comunidades` siguen funcionando. Si la actividad crece, el siguiente paso natural es paginarla o darle página propia; hoy está acotada a 10 + 10.

## ADR-21: `/popular` reemplaza a `/tops`

**Estado:** aceptada

**Contexto:** `/tops` apilaba cuatro rankings (posts, guardados, comunidades y usuarios) con un selector de período día/semana/mes/todo. Con el tiempo el contenido se solapó: los usuarios y las comunidades ya viven en el rail del sitio, los guardados en la pestaña del perfil, y el "top de posts del período" competía con las pestañas del feed sin una razón clara. Además cada ranking salía de una query distinta con `GROUP BY` y ventanas.

**Decisión:** `/popular` (con `/tops` redirigiendo 301) muestra una sola lista de posts con cuatro tabs que comparten el pager numerado: **recientes** (fecha), **más puntos** (`posts.points`, solo votados), **destacados** (puntos entre los posts creados en la última semana) y **mejores** (más comentarios, ordenado por subconsulta). El número de puesto es absoluto entre páginas (`Pagination.Rank`). El rail del sitio se mantiene; los rankings de guardados, comunidades y usuarios salen de la página.

**Consecuencias:** Una sola forma de presentar los posts mejor valorados y tres queries nuevas simples (fecha, puntos, ventana) más una con subconsulta de comentarios; las comunidades y usuarios siguen visibles en el rail. `idx_votes_created` y `idx_saved_created` dejaron de usarse para tops; **actualización:** como tampoco servían a las pestañas del perfil, se eliminaron y las pestañas "votados ±" pasaron a `idx_votes_user_created` (ver `docs/database.md`). "Destacados" ahora es por fecha de creación (no por fecha del voto), así que un post viejo no entra por recibir votos nuevos; si se quisiera esa semántica, habría que volver a la ventana de `votes.created_at`.

## ADR-22: Grilla de comunidades con contador de visitas

**Estado:** aceptada

**Contexto:** `/comunidades` listaba la actividad (últimos posts y comentarios) y el directorio en filas, con destacadas y recientes repetidas en el rail. La página no mostraba ninguna señal de "qué comunidad está viva" y las tarjetas no invitaban a unirse. No existía ninguna métrica de visitas.

**Decisión:** La página pasa a una grilla de tarjetas (`.community-grid` / `.community-card`) con nombre, **visitas de la última semana**, descripción, botón de unirse y posts/miembros, con tres tabs: **todos** (alfabético), **popular** (visitas de los últimos 7 días) y **recomendadas** (último comentario, sin comunidades vacías). Se agrega `community_visits(community_id, day, visits)` como contador agregado: cada vista de `/c/{slug}` hace un UPSERT (`visits + 1`) del día, sin guardar quién visitó, sin cookies y sin JavaScript. La creación de comunidades pasa a un `details` de la cabecera. Las vistas actividad/directorio y los cards destacadas/recientes del rail desaparecen (ADR-20 queda reemplazado en esa parte).

**Consecuencias:** Una sola página para descubrir comunidades y una señal simple de actividad, a costa de una escritura por vista de comunidad (UPSERT sobre la PK compuesta, índice `(day, community_id)` para la suma semanal) y de un contador que cuenta visitas, no visitantes únicos: recargar suma. _(Actualización: la grilla pagina por tab con el pager numerado y la cabecera muestra el total de la tab.)_ Es un número de vanidad y así se documenta; si se quisiera deduplicar por sesión habría que sumar una cookie o una tabla por usuario, con más costo y más superficie de privacidad.

## ADR-23: Sugerencias de búsqueda al tipear

**Estado:** aceptada

**Contexto:** El buscador del header solo navegaba a `/buscar`, así que había que ir a una página entera para saber si la query tenía resultados. El sitio ya tiene HTMX y una búsqueda por `LIKE` con escape de wildcards.

**Decisión:** `GET /buscar/sugerencias?q=…` devuelve un partial con hasta 5 usuarios y 5 posts (con el filtro de ocultos del usuario) y un enlace a la búsqueda completa; con menos de 2 caracteres responde un cuerpo **vacío** para que el contenedor quede `:empty`. El input del header dispara `input changed delay:250ms` con `hx-target="#sugerencias"`, y el dropdown se muestra solo con CSS (`:focus-within` + `:not(:empty)`), con `aria-live="polite"`. Enter sigue enviando el formulario a `/buscar` (funciona sin JS) y la ruta suma un rate limit por IP (90/min) porque es la que más se dispara mientras se tipea.

**Consecuencias:** Descubrimiento inmediato sin JavaScript propio, a costa de un endpoint extra golpeado por tecla (acotado por debounce y límite) y de un dropdown que no se puede recorrer con flechas: se elige con Tab o click y, si no hay resultados, el enlace a la búsqueda completa queda a mano. Si en el futuro se quiere navegación por teclado o resaltar coincidencias, hace falta JS propio y probablemente FTS5.

## ADR-24: Notificaciones en las transacciones existentes

**Estado:** aceptada

**Contexto:** El sitio no avisaba nada: para enterarse de un voto, un comentario o un seguidor nuevo había que mirar el post a mano. Tampoco había tabla ni event bus, y el proyecto evita dependencias y trabajos en background.

**Decisión:** Tabla `notifications(user_id, actor_id, kind, post_id, comment_id, created_at, read_at)` con dos índices (`(user_id, created_at DESC, id DESC)` para el listado y uno parcial `(user_id) WHERE read_at IS NULL` para el badge). Los avisos se insertan **dentro de las transacciones que ya existen**: voto a favor de post y de comentario (el negativo no avisa; alternar el voto no duplica el aviso y deshacerlo lo retira), comentario nuevo (al autor del post y, si es respuesta, también al autor del comentario padre) y follow (solo al crear, no al dejar de seguir). `notify()` descarta los avisos a uno mismo. `/notificaciones` lista 20 por página desde el rail del sitio (el tamaño sale de `cdc_por_pagina`, ADR-27) y marca todo como leído al abrirse; el header muestra el contador de no leídas (1 `COUNT` por request con sesión).

**Consecuencias:** Los avisos son consistentes con la acción que los genera (si la transacción falla, no queda aviso) y no hay background jobs. A cambio: el autor de un post recibe un aviso por cada comentario nuevo de su post, incluidas las respuestas (es su hilo, pero puede ser ruidoso); no hay agrupación ("3 personas votaron tu post") ni correo. Los toggles por tipo y el silencio llegaron con ADR-27 (`user_prefs`). `read_at` es por usuario y se marca al abrir la página, no por aviso.

## ADR-25: Mensajes privados 1 a 1

**Estado:** aceptada

**Contexto:** No había forma de escribirle a otro usuario por fuera de los comentarios públicos. Se pidió un botón de mensajes en el header; el sitio no usa JavaScript propio ni notificaciones push, así que la bandeja tiene que ser server-side.

**Decisión:** Tabla `messages(from_id, to_id, body, created_at, read_at)` con índices para la bandeja (`(to_id, created_at DESC, id DESC)`), la conversación (`(from_id, to_id, created_at DESC, id DESC)`) y los no leídos (parcial `(to_id) WHERE read_at IS NULL`). `/mensajes` arma la bandeja con `ROW_NUMBER()` (último mensaje por interlocutor, como `lastComments`) y los no leídos por remitente, paginada con un `COUNT(DISTINCT)` de interlocutores y el pager numerado; `/mensajes/{username}` lista la conversación paginada de 20, se lee del más viejo al más nuevo y marca los entrantes al abrirse (mismo criterio que las notificaciones y que `last_seen`). No hay auto-mensajes, el cuerpo está acotado a 1.000 caracteres y el POST tiene rate limit por IP (20/hora). El composer responde 303 (PRG).

**Consecuencias:** Mensajería directa sin WebSockets ni polling: se ve lo que está en la base al abrir la página, sin avisos en vivo ni "escribiendo…". La bandeja pagina por offset (una query de `COUNT(DISTINCT)` por página); si el volumen creciera, el paso siguiente sigue siendo el cursor. Marcar como leído en un GET es una escritura en una lectura, aceptada por el precedente de `last_seen`.

## ADR-26: La sesión vive en el rail, no en el header

**Estado:** aceptada

**Contexto:** El header tenía `[ajustes] [@usuario] [salir]` y, para anónimos, `[ingresar] [registrarse]`, mientras el rail del usuario mostraba la misma identidad (`@usuario`, rango, puntos) y un `[mi perfil]` que llevaba al mismo lugar que `@usuario`: dos accesos duplicados a la cuenta en la misma pantalla. Además el header se estaba llenando con los avisos.

**Decisión:** El header queda para navegación y estado: logo, secciones, buscador y `[ajustes] [notificaciones] [mensajes]` (con badge). El acceso a la cuenta vive en el rail del usuario: tarjeta con avatar, `@usuario`, rango y puntos, más `[mi perfil] [salir]`. Los anónimos no ven botones de sesión en el header: la invitación "únete a cdc" del rail es el único acceso y, para que las páginas `documento` (que no tienen rail) no queden sin puerta, el layout agrega ese mismo card al pie de la columna cuando no hay sesión.

**Consecuencias:** Un solo lugar para la cuenta y un header más corto, que en mobile deja de apilar botones de sesión. A cambio, un anónimo en mobile ve la invitación al final del contenido (el header ya no la ofrece) y las páginas de información dependen del card al pie para no ser un callejón sin salida. Si en el futuro se agrega un menú de cuenta desplegable, el lugar natural sigue siendo el rail.

## ADR-27: Preferencias de presentación en cookies y de cuenta en `user_prefs`

**Estado:** aceptada

**Contexto:** `/settings` solo ofrecía paleta y modo (cookies, ADR-12). El resto de la experiencia no era configurable y había decisiones nuevas por tomar: apariencia y lectura (densidad, ancho, tipografía, rails, tab inicial del feed, posts por página), cuenta (bio, contraseña, sesiones, borrado) y avisos/privacidad. Guardar todo en cookies ataría la cuenta al navegador; guardar todo en la BD obligaría a migrar hasta lo que hoy funciona anónimo.

**Decisión:** Dos almacenamientos según el alcance.

- **Presentación y lectura: cookies por dispositivo** (`cdc_densidad`, `cdc_ancho`, `cdc_fuente`, `cdc_links`, `cdc_imagenes`, `cdc_rails`, `cdc_historial`, `cdc_tab`, `cdc_cita`, `cdc_por_pagina`), con el mismo patrón que paleta y modo: allowlist en el servidor, default en código y `HttpOnly`/`Lax`/1 año. Funcionan sin sesión; el servidor las baja a atributos `data-*` de `<html>` y las resuelve el CSS (sin JS nuevo).
- **Cuenta, avisos y privacidad: `user_prefs`** (una fila por usuario, PK `user_id`), con los defaults en código cuando la fila no existe (no se crea al registrarse).
- El panel `/settings` es **una sola página con secciones en tabs** (`?tab=apariencia|lectura|cuenta|avisos|privacidad`, layout tablón) y un `<form>` por acción (`/settings` presentación, `/settings/historial`, y con sesión `/settings/perfil`, `/settings/password`, `/settings/cuenta`, `/settings/avisos`, `/settings/privacidad`). Los anónimos ven solo apariencia y lectura. _(Actualización: las secciones pasaron a tabs; ver `docs/design.md`.)_

**Consecuencias:** Cada preferencia vive donde corresponde: la presentación no ensucia la BD ni exige sesión, y la cuenta/avisos siguen al usuario entre dispositivos. A cambio, la presentación **no viaja** entre dispositivos (decisión deliberada, es del navegador), cada preferencia nueva paga validación server-side y su regla CSS, y el HTML suma unos pocos atributos. Los rails apagados también saltean sus queries (el rail del usuario no corre sus 4 consultas y el del sitio devuelve vacío). _(Actualización: el alcance de densidad, texto, ancho e historial y el cierre explícito de sesiones se ajustaron en ADR-35.)_

## ADR-28: Versionado de sesión para cerrar todas las sesiones

**Estado:** aceptada

**Contexto:** Las sesiones son cookies firmadas sin estado (ADR-3): cambiar la contraseña no cerraba las demás sesiones (la firma seguía siendo válida hasta expirar) y no había forma de revocarlas sin rotar `CDC_SECRET`, que cierra las de todo el mundo. Con cuenta y contraseña editables en `/settings` hacía falta una revocación real.

**Decisión:** `users.session_version` (default 0) y `Session.Version` en el payload firmado; `withSession` solo acepta la cookie si `sess.Version` coincide con la fila del usuario. Cambiar la contraseña sube la versión y **re-firma la cookie actual**, así la sesión que hizo el cambio sigue viva y las demás quedan invalidadas al instante. Un usuario borrado tampoco puede volver a entrar (la fila no existe). No hay listado de sesiones ni revocación individual.

**Consecuencias:** Revocación global barata sin tabla de sesiones y sin tocar `CDC_SECRET`. Las cookies emitidas antes de este cambio tienen `Version` 0 y siguen valiendo (el default de la columna es 0), así que el deploy no desloguea a nadie. A cambio, no se puede cerrar una sola sesión ajena ni ver cuántas hay; si eso hiciera falta, el paso siguiente es una tabla de sesiones (ver ADR-3).

## ADR-29: Bloqueos mutuos con filtrado en las consultas

**Estado:** aceptada

**Contexto:** Faltaba una forma de cortar el contacto con otra cuenta: `who_can_message` (ADR-27) tapa los mensajes, pero no el contenido ni los avisos. Un bloqueo tiene que ser de efecto mutuo (si A bloquea a B, ninguno ve al otro) y barato de consultar en un sitio con SQLite y `MaxOpenConns(1)`.

**Decisión:** Tabla `blocks(blocker_id, blocked_id, created_at)` con PK compuesta `(blocker_id, blocked_id)`, `CHECK blocker_id <> blocked_id` e índice `idx_blocks_blocked(blocked_id, created_at DESC)` para la dirección inversa. El bloqueo es dirigido en la fila pero **mutuo en el efecto**: los filtros se aplican en las dos direcciones con subconsultas `NOT IN` en las consultas que ya existían:

- `visiblePosts` (ocultos propios + autores bloqueados) en feed, comunidad, búsqueda, popular y sugerencias; `notBlockedPosts` en las pestañas del perfil (ahí los ocultos se listan a propósito).
- `visibleComments` en el árbol de comentarios.
- `visibleUsers` en top usuarios y sugerencias del rail.

Además: perfil y detalle de post de un bloqueado dan 404; seguir, votar, guardar, ocultar, comentar y responder validan el bloqueo antes de ejecutar; `notify()` descarta avisos entre bloqueados; y al crear el bloqueo se borran en la transacción los follows y los avisos entre ambos (sin ellos, lo ya escrito seguiría apareciendo en el rail o en los avisos). El bloqueo se activa desde el perfil (`POST /u/{username}/block`, partial `block_button` con HTMX) y se deshace desde la sección "bloqueados" de `/settings`.

**Consecuencias:** El bloqueo es inmediato y completo sin tocar cada handler de contenido: alcanza con que las consultas pasen por los helpers. A cambio, cada consulta de listado paga dos subconsultas más (cubiertas por los índices de `blocks`, verificado con los tests de EXPLAIN) y los comentarios de un bloqueado desaparecen del árbol aunque tengan respuestas de terceros: las respuestas quedan huérfanas y se muestran como raíz del árbol, que es preferible a dejar el hueco visible. No hay lista de "quién me bloqueó" (a propósito) ni bloqueo parcial (silenciar sin cortar el perfil); si se necesitara, sería una fila más con otro tipo.

---

## ADR-30: Topes del árbol de comentarios en el detalle

**Estado:** actualizada por ADR-46

**Contexto:** El detalle cargaba y renderizaba **todos** los comentarios del post, con recursión de template y sin profundidad máxima: un hilo con miles de comentarios o una cadena muy profunda castigaba la memoria, el HTML y el navegador.

**Decisión:** `commentsForPost` carga como máximo los **últimos 500** comentarios (`maxCommentsPerPost`, `ORDER BY created_at DESC LIMIT 500` y luego se invierte para mostrar el hilo del más viejo al más nuevo) y el detalle avisa "mostrando los últimos N de M" cuando recorta; M sale de un COUNT con el mismo filtro de visibilidad que el árbol, así el aviso no se dispara por comentarios de bloqueados. La profundidad se acota en el armado del árbol (`maxCommentDepth = 8`): las respuestas más profundas se cuelgan del **mismo nivel** que su padre en el tope, de modo que no se pierde contenido y la indentación no crece sin límite. Los comentarios fuera de la ventana siguen accesibles por ancla (`#c{id}`) y los huérfanos (padre fuera de la ventana, padre de otro post o autor bloqueado) se muestran como raíz, como ya hacía ADR-29.

**Consecuencias:** El costo del detalle queda acotado por post y la indentación por 8 niveles. A cambio, un hilo viejo puede no mostrar sus primeros comentarios (el enlace `>>N` a un comentario fuera de la ventana sigue linkificado pero no resuelve a un ancla presente) y el árbol se arma en memoria con los nodos cargados. Si un hilo necesitara todo su historial, el paso siguiente es paginar el hilo o cargar por ramas; si la profundidad real importara más que el costo visual, alcanza con subir `maxCommentDepth`.

---

## ADR-31: CSRF también en login y registro (token anónimo)

**Estado:** reemplazada por ADR-46

**Contexto:** El middleware validaba el token solo en POSTs con sesión, así que `POST /login` y `POST /register` quedaban abiertos: un sitio externo podía loguear a la víctima en la cuenta del atacante (login CSRF) y, desde ahí, hacer que lo que publique, vote o guarde caiga en la cuenta ajena.

**Decisión:** `withCSRF` valida el token en **todo** POST. Para los anónimos el token es `HMAC(secret, 0)` —el mismo esquema con el userID en 0—, que los formularios de login y registro incluyen como campo oculto y que el `<meta name="csrf">` de todas las páginas expone. Ningún userID real es 0, así que el token anónimo no vale para acciones autenticadas ni al revés.

**Consecuencias:** Login y registro dejan de ser CSRF-eables sin sumar estado ni cookies nuevas, y cualquier ruta POST futura queda cubierta por defecto (también las anónimas). A cambio, un formulario POST que no incluya el token recibe 403, y el token anónimo es estático hasta rotar `CDC_SECRET`: filtrarlo solo permite enviar esos dos formularios desde fuera, que es exactamente lo que la víctima ya puede hacer.

---

## ADR-32: Edición y borrado de posts por el autor

**Estado:** aceptada

**Contexto:** Un post publicado era inmutable: un error de tipeo solo se corregía borrando la cuenta. El roadmap v2 pedía edición/borrado y había que decidir quién, con qué límites y qué pasa con lo que cuelga del post (comentarios, votos, guardados, avisos).

**Decisión:** Solo el **autor** edita y borra su post (el admin se suma en ADR-33). La edición vive en `GET/POST /posts/{id}/edit`: conserva el `kind` (un corto no se convierte en largo), aplica las mismas reglas que publicar (`validatePostContent`) y marca `posts.edited_at`; el detalle muestra "editado hace …". El borrado vive en `POST /posts/{id}/delete` y pide escribir `borrar` para confirmar (mismo patrón que el borrado de cuenta, sin JS). La cascada es explícita en una transacción (`deletePost`): comentarios, votos de posts y de comentarios, guardados, ocultos y avisos que referencian el post o sus comentarios; después se borra el post. Tras borrar se vuelve a la comunidad (`/c/{slug}`).

**Consecuencias:** El autor puede corregir y deshacer sin dejar basura colgando ni avisos apuntando a contenido inexistente. A cambio: el borrado es duro y sin papelera, un `>>N` de otro post queda sin destino (el link sigue, el ancla no), y la edición no guarda historial ni avisa a quien votó o comentó; si se necesitara trazabilidad, el paso siguiente es una tabla de revisiones. Los votos del post editado se conservan.

---

## ADR-33: Moderación con admins por `CDC_ADMIN` y reportes

**Estado:** aceptada

**Contexto:** No había roles (ADR-18), ni forma de reportar, ni de quitar contenido ajeno. Moderar exige decidir quién puede (y cómo se otorga), cómo se enteran y qué pasa con lo reportado.

**Decisión:** Tres piezas.

- **Rol:** `users.is_admin`, sincronizado en cada arranque con `CDC_ADMIN` (lista de usernames separada por comas): la variable es la fuente de verdad y todo usuario fuera de la lista queda en `false`. En dev, si `CDC_ADMIN` está vacío, el admin por defecto es `admin` (el del seed).
- **Reportes:** tabla `reports(reporter_id, post_id, comment_id, reason, created_at, resolved_at, resolved_by)`, con índices únicos parciales por `(reporter, post)` y `(reporter, comment)`: repetir el reporte es un no-op. Cualquier usuario con sesión reporta desde el detalle del post o del comentario (un `<details>` con motivo opcional ≤ 200, sin JS); no se puede reportar contenido propio ni de un bloqueado.
- **Cola:** `/moderacion` (solo admins; el resto ve 404) pagina los pendientes, resuelve el objeto reportado y ofrece **descartar** o **borrar el contenido**, que usa `deletePost`/`deleteComment` y limpia también los reportes. El admin suma un botón `borrar` en posts y comentarios ajenos; el borrado por el autor sigue igual (ADR-32). `deleteComment` borra de a un comentario: las respuestas quedan huérfanas y se muestran como raíz (criterio de ADR-29).

**Consecuencias:** Moderación completa sin UI de roles ni estado de sesión extra (el flag viaja en la fila del usuario que ya se lee por request). A cambio: no hay historial de moderación ni aviso al autor cuando se le borra el contenido, no hay apelación ni reportes con categorías, y varios reportes del mismo objeto son varias filas (el admin las ve todas y cada acción borra el contenido una sola vez). Si la moderación creciera: tabla de auditoría de acciones, avisos de moderación y estados de reporte (visto/en revisión/resuelto) en vez del booleano `resolved_at`.

---

## ADR-34: Catálogo de temas con identidad y tipografía por tema

**Estado:** aceptada

**Contexto:** ADR-12 dejó el sistema de paletas por override de tokens, pero el catálogo creció copiando escalas de color (`verde`, `morado`, `rojo`, `rosa`, `gris`, `cafe`, `naranja`): ocho variantes del mismo diseño que solo cambiaban el tono, sin identidad propia. Solo `yotsuba` y `burichan` tenían genealogía real de imageboard, y el sistema no permitía nada más que colores.

**Decisión:** Reemplazar los temas nombrados por color por un catálogo curado de nueve, cada uno con nombre, linaje y paleta elegida a mano, con claro y oscuro propios: `azul` (default de la marca), `yotsuba` y `burichan` (4chan), `tomorrow` (Tomorrow Night), `photon` (minimalista), `terminal` (fósforo verde), `futaba` (2chan), `pergamino` (papel sepia) y `vino` (borgoña). El mecanismo de tokens no cambia (ADR-12), pero cada tema puede redefinir `--font-sans` (`terminal` en mono, `pergamino` en serif) y `/settings` lista cada tema con nombre, una línea de concepto y una muestra de cuatro colores (fondo, bloque, título, link). La lista de Go pasa a `[]Palette{ID, Label, Blurb}` y `TestPalettesHaveCSS` verifica que cada id tenga sus bloques `.tema-{id}` y `.tema-{id}.dark` en el CSS embebido, para que la lista y el CSS no se desincronicen.

**Consecuencias:** Agregar un tema sigue siendo CSS + una entrada en la lista, ahora con la garantía del test. Las cookies de los temas retirados caen al default por la allowlist, sin migración ni borrado de cookies. Los pares tinta/fondo, link/bloque y título/fondo cumplen AA en los nueve temas; `greentext` y el verde de nombres conservan los colores icónicos de 4chan (por debajo de AA, como ya pasaba en `azul`). El oscuro de `azul` sigue siendo el bloque base `.dark`; el resto mantiene `.tema-{id}.dark`. Si el catálogo creciera mucho, el siguiente paso es agrupar temas por familia en `/settings`.

---

## ADR-35: Alcance de las preferencias de presentación y cierre de sesiones explícito

**Estado:** aceptada

**Contexto:** ADR-27 dejó las preferencias de presentación en cookies y el panel en tabs, pero algunas prometían más de lo que hacían: la densidad compacta solo alcanzaba posts, comentarios y filas (no grillas, rails ni rankings), el tamaño de texto movía el cuerpo pero no las utilidades en `rem` (metadatos, botones, tabs), el ancho fluido no estira documentos ni autenticación, y "ocultar último visitado" seguía grabando la cookie `cdc_recent`. Además, la única forma de cerrar las demás sesiones era cambiar la contraseña (ADR-28), una acción con otro propósito.

**Decisión:** Cinco ajustes, sin cambiar el mecanismo:

- **Densidad**: compacta también `.community-card`, `.sidebar-card`, `.rank-row` y los gaps de `.catalog-grid`/`.community-grid`. La navegación (`.page-head`, `.tabs`, `.pager`) y los controles (`.btn`) quedan cómodos a propósito.
- **Tamaño de texto**: token `--texto-escala` (default 1) que multiplica `--text-xs|sm|base|lg` y el `font-size` del cuerpo; `cdc_fuente` 12 y 15 setean `calc(12 / 13)` y `calc(15 / 13)`. El layout (paddings, anchos, iconos) no escala: la preferencia cambia el tipo, no hace zoom. Los cuatro `text-[10px]/[11px]/[12px]` (flechas de voto y micro etiquetas) quedan fijos.
- **Ancho**: fluido estira el contenedor del tablón; los documentos y la autenticación conservan su `max-w-3xl` por medida de lectura, y la etiqueta de `/settings` lo aclara.
- **Historial**: `cdc_historial=no` no registra (`pushRecent` no corre) y borra lo ya guardado al guardar la preferencia; "limpiar último visitado" sigue disponible.
- **Sesiones**: `POST /settings/sesiones` sube `session_version` y re-firma la cookie actual reutilizando el mecanismo de ADR-28 (compartido con el cambio de contraseña y actualizado en ADR-46). Sigue sin haber listado ni revocación individual.

**Consecuencias:** Cada preferencia hace lo que dice, y `TestStaticPrefsCSS` cuida que la escala y los selectores de densidad sigan en el CSS servido. Apagar el historial descarta lo guardado (reencender arranca de cero) y cerrar las demás sesiones deja de exigir cambiar la contraseña. Si algún día se quisiera zoom real del layout, es cambiar la unidad base, no la escala del tipo.

---

## ADR-36: Pieles de tema más allá de los tokens de color

**Estado:** aceptada

**Contexto:** ADR-34 dejó un catálogo de temas con identidad, pero el mecanismo solo permitía cambiar tokens de color y `--font-sans`. Estéticas como frutiger aero (vidrio, cielo, brillos) o y2k cromado (metal, biseles) no se pueden expresar solo con colores: necesitan degradados, sombras, radios y tipografía display. Meter esas reglas en los componentes base habría contaminado el diseño plano del resto de los temas.

**Decisión:** Sumar dos temas con **piel propia**, `frutiger` y `cromo`, sin cambiar el mecanismo de selección (cookie `cdc_tema`, allowlist, `theme.js`, `.tema-{id}`/`.tema-{id}.dark`). Cada piel define variables propias (`--frutiger-*`, `--cromo-*`) y un bloque de CSS sin capa, scopeado a `.tema-{id}`, que viste los componentes compartidos: fondo del body, header/footer, posts, comentarios, cabeceras, botones, tabs, pager, campos, portadas y la muestra de `/settings`. El modo oscuro redefine las mismas variables en `.tema-{id}.dark`. Todo es CSS puro (degradados, biseles, `background-clip: text`): no hay imágenes, fuentes ni requests nuevos. `TestThemeSkinsHaveCSS` verifica que las variables y selectores de piel lleguen al CSS embebido, además del contrato de tokens que ya cuidaba `TestPalettesHaveCSS`.

**Consecuencias:** Un tema nuevo puede quedarse en tokens (los nueve anteriores) o sumar una piel cuando la estética lo justifique; la piel no afecta a los demás temas porque va scopeada. Las reglas sin capa ganan sobre las utilidades de Tailwind, así que cada piel debe reponer los estados que pisa (hover, activo, disabled) y mantener AA en tinta, títulos, links y alertas. El catálogo pasa a once temas; si sigue creciendo, conviene agruparlo por familia en `/settings` antes que seguir sumando filas. _(Actualización: el metal de `aluminio` usa un SVG inline de ruido en ADR-42.)_

---

## ADR-37: Segunda ola de temas de homenaje y catálogo agrupado

**Estado:** aceptada

**Contexto:** ADR-36 dejó el mecanismo de pieles y dos temas (frutiger y cromo), pero el catálogo seguía sin cubrir las interfaces que definieron la estética de escritorio entre 1995 y 2010. Además, con once temas la lista plana de `/settings` ya era larga, y la deuda anotada en ADR-34 (agrupar por familia) empezaba a notarse.

**Decisión:** Sumar cinco temas de homenaje, todos con piel propia y claro/oscuro: `aqua` (mac os x: escritorio azul, pinstripes en las barras, botones de gel con brillo y pie tipo dock), `aluminio` (panther/leopard: aluminio cepillado con brillo central, paneles de contenido blancos y selección azul), `luna` (windows xp: fondo crema, barra azul con degradados suaves, controles beige, tabs con filo naranja y posts blancos sobre superficies secundarias crema), `aero` (vista/7: vidrio ahumado, aurora verde-teal y brillo cian) y `noventa` (windows 9x: escritorio teal, ventana gris con biseles duros, barra azul marino y tipografía MS Sans Serif). Se refinan `frutiger` (paneles de vidrio más marcados, controles tipo píldora, barra de página propia) y `cromo` (metal con más contraste, biseles más profundos, barra de página y títulos con tratamiento display). El catálogo pasa a 16 temas y `/settings` los agrupa por familia: `base`, `imageboards`, `clásicos`, `sistemas` y `2000s`. Cada familia se arma desde `Palette.Family` y `paletteGroups()`, sin tocar el mecanismo de selección (cookie `cdc_tema`, allowlist, `theme.js`, `.tema-{id}`).

**Consecuencias:** El formulario de apariencia queda navegable aunque el catálogo siga creciendo, y agregar un tema requiere elegir familia además de CSS + entrada en `paletas`. Las pieles nuevas usan stacks de fuentes del sistema (Lucida Grande, Tahoma, Segoe UI, MS Sans Serif) y solo CSS: no se agregan fuentes ni imágenes. `TestPaletteGroupsCoverCatalog` cuida que ninguna paleta quede fuera de una familia; `TestSettingsGroupsPalettes` que los encabezados lleguen al HTML; `TestPalettesHaveCSS` y `TestThemeSkinsHaveCSS` siguen cubriendo el contrato con el CSS embebido. Los temas de homenaje priorizan la lectura: tinta/fondo y títulos/superficie cumplen AA, y los efectos (cromo, vidrio, biseles) se reservan para chrome, bordes y controles; `greentext` y el verde de nombres conservan los colores icónicos de imageboard, como en el resto del catálogo. _(Actualización: la familia `clásicos` se retiró en ADR-38, que deja el catálogo en 11 temas.)_

---

## ADR-38: Retiro de la familia clásicos y acabado de los temas de sistemas

**Estado:** aceptada

**Contexto:** ADR-37 dejó 16 temas agrupados. La familia `clásicos` (`tomorrow`, `photon`, `terminal`, `pergamino`, `vino`) no tenía un linaje común: eran variantes de color que competían con imageboards y sistemas y alargaban el formulario. Además, los temas de sistemas arrastraban deuda visual: `aqua` mantenía campos y barras de título claros en modo oscuro por valores hardcodeados, los `:hover` de `btn-primary` de `aqua`, `aluminio`, `luna` y `aero` volvían a un degradado claro, faltaban estados `:active` y `:focus`, y componentes como `kind-option`, `code` y la flecha del `select` no seguían la piel.

**Decisión:** Retirar las cinco paletas de `clásicos` del catálogo, dejando 11 temas en cuatro familias: `base`, `imageboards`, `sistemas` y `2000s`. Las cookies y los POST con ids retirados caen a `azul` por la allowlist, sin migración. En los temas de sistemas, cada piel define variables propias para campo, título, botón presionado y hover del primario, con su par claro/oscuro; el `select` usa el token `--select-arrow` que cada tema redefine con su acento; se cubren `kind-option`, `code`, `:focus-visible` y `:active`; `frutiger` oscuro define su propia superficie de campo (antes quedaba clara sobre tinta clara) y el `select` de cada piel repinta la flecha con su acento como única capa de fondo; y se suma chrome decorativo: semáforos en `aqua`/`aluminio`, controles de ventana en `luna`/`aero` y botón de cerrar en `noventa`. El oscuro de `aqua` y `aluminio` conserva la identidad del claro —azul profundo con pinstripes y metal cepillado grafito azulado— en vez de cambiar a un graphite neutro. En el acabado fino, `aqua` usa botones de gel con una capa de brillo, `aluminio` lleva el metal cepillado de Finder al toolbar y a los rails, y `luna` suma barra azul con brillo de plástico, logo y botones verdes estilo Inicio y rails del mismo blanco que los posts. `TestSkinThemesDarkMode` verifica que cada bloque `.tema-{id}.dark` redefina las variables de chrome y campos, y `TestPalettesHaveCSS` documenta que los ids clásicos no vuelven.

**Consecuencias:** El catálogo queda más corto y las familias restantes tienen un criterio claro. Los temas de sistemas mantienen su identidad también en oscuro y los controles se sienten nativos en ambos modos. No hay migración de cookies: quien tenía un tema retirado vuelve a `azul`. Los ADR-34 y ADR-37 quedan como registro histórico de las etapas anteriores; si se retira otra familia, se repite el patrón: sacar la entrada de `paletas`, borrar sus bloques CSS, ajustar documentación y sumar los ids al test de retiro. _(Actualización: el acabado de pinstripes y botones de `aqua` se detalla en ADR-39, el retiro de semáforos, pie y superficies en ADR-40, el metal de `aluminio` en ADR-41, el retiro de los controles de ventana en ADR-43 y la paridad de acabado entre modos en ADR-44.)_

---

## ADR-39: Pinstripes neutros y botones de gel en aqua

**Estado:** aceptada

**Contexto:** ADR-38 dejó a `aqua` con chrome decorativo y controles tipo gel, pero los pinstripes del modo claro usaban azules (`#D8E6F2`, `#E7F0F8`) que teñían la barra y competían con el escritorio. Los botones, además, no reproducían el gloss de Aqua ni el par azul/gris de la referencia: se leían como variantes planas del tema.

**Decisión:** En el modo claro de `aqua`, la barra del sitio y la cabecera de página usan pinstripes en escala de grises (`#FFFFFF`/`#E2E2E2`) sobre un degradado neutro, sin azul. Los controles de navegación y acción (`nav-link`, `btn`, `tag`, pager, `vote-btn`, `icon-btn`, `tab` y `kind-option`) pasan a cápsulas de `20px` con borde negro al 50% y sombra suave; el fondo es el gris de Aqua (`#C5C5C5 → #FFFFFF 80%`) y el estado activo o primario usa el azul (`#0342B9 → #83DFFD`) con texto negro en claro, como en la referencia; el oscuro conserva el texto blanco. El gloss vive en un `::after` con `mix-blend-mode: color-dodge`, `opacity: .5` (`.35` en los azules) y `z-index: -1`, de modo que queda encima del fondo y debajo del texto y no captura clicks. El gloss se limita a `:not(.dark)`: el modo oscuro conserva sus degradados propios. _(Actualización: desde ADR-44 el gloss se comparte en ambos modos.)_

**Consecuencias:** La barra de `aqua` deja de estar teñida y el escritorio azul recupera el protagonismo; los controles se parecen al Aqua de la referencia sin perder los estados hover, active y disabled. El gloss exige `position: relative`, `isolation: isolate` y `overflow: hidden` en cada control para recortarse a la cápsula y no mezclarse con la página; si otro tema quiere el mismo efecto, conviene repetir el patrón scopeado en lugar de globalizarlo. `TestAquaLightChrome` cuida que los pinstripes claros no vuelvan al azul y que el gloss llegue al CSS embebido. _(Actualización: los semáforos, el pie y las superficies planas se ajustan en ADR-40.)_

---

## ADR-40: Pie y superficies de aqua, sin semáforos

**Estado:** aceptada

**Contexto:** ADR-39 dejó los controles de `aqua` como gel, pero la cabecera conservaba los semáforos de ventana, los enlaces del pie seguían siendo cajas planas fuera del lenguaje de botones y algunos paneles que debían ser blancos mantenían degradados. Además, las barras de tabs mostraban un fondo blanco en lugar de continuar los pinstripes del chrome, que era el error más visible en `/settings`.

**Decisión:** Retirar los semáforos de `aqua` (los demás temas de sistemas conservan su chrome). El pie usa `--aqua-barra` como fondo y sus enlaces principales (`noticias`, `blog`, `faq`, `reglas`, `soporte`, `publicidad`, `prensa`, `bienvenida`) se suman al gel de Aqua, con separación entre cápsulas. Los paneles que eran solo blancos (`page-head`, posts, comentarios, tarjetas, catálogo, vacíos, sugerencias) pasan a blanco plano (`--aqua-panel: #FFFFFF`), y las barras de tabs usan `--aqua-barra` para que las líneas horizontales sigan detrás de los botones. La división de los controles deja de ser negro semitransparente y pasa a gris opaco (`--aqua-borde-boton: #6B6B6B`); los bordes y sombras del chrome claro (`--color-borde`, `--aqua-borde`, `--aqua-brillo`) también pasan a escala de grises para que el azul del relleno no tiña el contorno. El modo oscuro conserva sus superficies y su degradado de pie.

**Consecuencias:** El pie deja de ser una superficie de contenido y se lee como chrome del tema; las tabs y el pie comparten los pinstripes con la cabecera, así que los botones nunca quedan sobre un blanco suelto. Los paneles planos reducen el ruido visual y dejan el gel como único degradado de las superficies. Si otro tema quiere botones en el pie, conviene repetir el selector scopeado en lugar de tocar el template compartido. `TestAquaLightChrome` verifica que no vuelvan los semáforos, que las tabs usen los pinstripes, que los enlaces del pie reciban el gloss y que bordes y divisiones sean grises. El oscuro de `aqua` conserva su paleta y su pie con degradado; solo las tabs heredan sus pinstripes oscuros. _(Actualización: los controles de ventana de los demás temas se retiraron en ADR-43; el pie oscuro pasó a usar `--aqua-barra` y las superficies oscuras a ser planas y grises en ADR-44.)_

---

## ADR-41: Aluminio cepillado en el chrome y botones rectos

**Estado:** aceptada

**Contexto:** ADR-38 había llevado el metal cepillado al toolbar y a los rails, y los botones conservaban el gel redondeado propio. Las referencias de Panther/Leopard muestran el metal en la ventana (barra, fondo y pie), mientras el contenido y los rails son blancos; los controles nativos son rectangulares y comparten el gel de Aqua. El primer intento de esta piel usaba `background-attachment: fixed` en el fondo, el header y el pie con tres capas de gradientes, lo que obligaba a repintar la textura en cada scroll.

**Decisión:** El metal cepillado se concentra en el chrome: el fondo de página usa `--alu-metal` y el header y el pie lo heredan (`--alu-barra: var(--alu-metal)`), con una capa de grano horizontal fino y una base con variación vertical suave, sin `background-attachment: fixed`; el header y el pie van sin borde ni sombra propios. La barra de página, las tabs y los rails usan `--alu-panel` (blanco plano en claro, panel oscuro en oscuro), sin degradado. Los botones copian el gel de `aqua` (gris/azul, gloss `::after` con `color-dodge`, borde gris opaco) pero con `--alu-radio-boton: 0`; los enlaces principales del pie se suman al gel. En claro, el azul activo usa texto negro; en oscuro conserva el blanco. Los semáforos de la barra de página se mantienen, como en la referencia de Finder, y el modo oscuro conserva su metal.

**Consecuencias:** El scroll deja de repintar la textura del viewport: al no fijar el fondo, el metal se pinta con la página y el header sticky no arrastra un repintado por frame. El metal deja de competir con el contenido y las tres columnas se leen sobre blanco; el chrome (header, fondo y pie) conserva la textura horizontal de la ventana de Panther/Leopard, sin líneas verticales, bordes ni brillos agregados. Los botones de gel comparten el lenguaje de `aqua` sin perder la identidad de aluminio. `TestAluminioChrome` verifica que el metal esté en body/header/footer, que la barra central, las tabs y los rails usen `--alu-panel`, que las esquinas sean suaves, que el header no tenga borde/sombra, que no vuelva `background-attachment: fixed` y que el gloss llegue al CSS embebido. _(Actualización: la textura de gradientes se reemplazó por un SVG inline con `feTurbulence` en ADR-42. Las esquinas de los controles pasan a `0.25rem` y el gloss recupera su forma ovalada; el redondeo interior no debía quitarse. Los semáforos se retiraron en ADR-43. El gel oscuro se alinea con el claro en ADR-44.)_

---

## ADR-42: Metal de aluminio con SVG inline

**Estado:** aceptada

**Contexto:** ADR-41 aproximó el brushed metal con gradientes repetidos, pero el resultado se leía como líneas horizontales regulares y no como el grano orgánico de la referencia. El CSS puro no puede generar ruido; una imagen externa rompería el binario embebido y sumaría un request.

**Decisión:** Generar la textura con un SVG inline de 512×512 en un data URI: `feTurbulence` fractalNoise con `baseFrequency="0.015 0.65"`, cuatro octavas, `stitchTiles="stitch"`, desaturación, blur horizontal y transferencia lineal; el SVG lleva la base gris y una capa de ruido. `--alu-metal` guarda el data URI y body, header y footer lo repiten con `background-size: 512px 512px`, sin `background-attachment: fixed`. El modo oscuro usa una variante con base `#171D23`. El SVG viaja dentro del CSS embebido: no hay archivo nuevo ni request.

**Consecuencias:** El metal se acerca al brushed de la referencia y mantiene el scroll liviano: el tile se rasteriza una vez y se repite; no se fija al viewport. El CSS crece ~1.8 KB por las dos variantes. `TestAluminioChrome` verifica que el data URI tenga `feTurbulence` y que no vuelva el fondo fijo. El resto del catálogo sigue con pieles de gradientes.

---

## ADR-43: Sin controles de ventana decorativos

**Estado:** aceptada

**Contexto:** Las pieles de sistemas imitaban el chrome de macOS y Windows con semáforos, controles de ventana y un botón de cerrar. Son decorativos: no tienen interacción y ensucian la barra de página, sobre todo cuando el título y la meta son lo único que importa.

**Decisión:** Retirar los semáforos de `aluminio`, los controles de ventana de `luna` y `aero` y el botón de cerrar de `noventa`. La barra de página queda solo con título y meta en todos los temas. Se eliminan `--alu-luces`, `--luna-ventana`, `--vista-ventana` y los pseudo-elementos `::before`/`::after` que los dibujaban; `aqua` ya los había perdido en ADR-40.

**Consecuencias:** La cabecera de página queda consistente y sin chrome ficticio en todo el catálogo. Los temas conservan su identidad por color, tipografía y textura, no por botones que no hacen nada. `TestThemeSkinsHaveCSS` verifica que ninguna de esas variables o selectores vuelva al CSS embebido.

---

## ADR-44: Paridad de acabado entre los modos de aqua y aluminio

**Estado:** aceptada

**Contexto:** Los modos oscuros de `aqua` y `aluminio` habían derivado en una piel distinta: paneles con degradado, botones azulados sin gloss y, en `aqua`, pinstripes en todo el escritorio y un pie con degradado suelto. El claro, en cambio, usa superficies planas, gel gris neutro con burbuja y el chrome rayado solo en header, tabs y pie. Al alternar claro/oscuro el tema se sentía como dos diseños diferentes.

**Decisión:** Unificar el acabado. En `aqua` el panel oscuro pasa a gris casi negro (`#1F1F1F`, igual que `--color-bloque`), los campos a `#141414`, los hover y comentarios alternos a otros grises profundos y el chrome (`--aqua-barra`) pierde el tinte azul: pinstripes blancos sobre una escala de grises (`#2A2A2A → #202020 → #181818`). El escritorio pierde los pinstripes globales y el pie vuelve a `--aqua-barra`, como el claro. Los botones no seleccionados usan un gel grafito (`#22272B → #363D44`) con texto claro, mientras el seleccionado y el primario conservan el azul Aqua del claro (`#0342B9 → #83DFFD`) con texto negro; el gloss `::after` se comparte (`.3` en oscuro, `.35` en los azules). Los tokens de los botones oscuros viven en `.tema-{id}.dark` y los azules se heredan del claro, así el seleccionado no puede desincronizarse. `aluminio` mantiene su metal y sus paneles planos; solo ajusta el gel no seleccionado y el texto.

**Consecuencias:** Cambiar de claro a oscuro ya no cambia el lenguaje del tema: mismas superficies planas, mismos controles de gel (oscuros si no están seleccionados) y mismo chrome rayado/metalizado, solo con otra paleta. En `aqua` oscuro las superficies casi negras y el chrome neutro dejan que el azul seleccionado lleve el color sin grises medios. `TestAquaAluminioDarkParity` verifica superficies y gel oscuros, el azul del claro en el seleccionado, gloss compartido, pie con barra y ausencia de pinstripes azules o globales en `aqua`.

---

## ADR-45: Taskbar y gloss de vidrio en aero

**Estado:** aceptada

**Contexto:** `aero` ya tenía la aurora verde de Vista, el header de vidrio oscuro y los paneles claros de 7, pero el pie seguía usando la barra clara de las ventanas y los controles no tenían el brillo de vidrio de las referencias. El resultado mezclaba dos chromes y se quedaba corto de acabado Aero.

**Decisión:** Mantener la aurora verde y los paneles claros, y pulir el resto. El pie abandona `--vista-barra` y usa `--vista-barra-lateral`, el mismo vidrio oscuro del header, con texto claro, blur y una sombra hacia arriba; sus enlaces principales pasan a botones translúcidos oscuros con gloss. Los controles (`btn`, `tag`, pager, vote/icon, tab, kind-option y nav-link activo) suman una capa `::after` con `mix-blend-mode: color-dodge` y `--vista-gloss` (`.4` en claro, `.25` en oscuro). La barra de página sigue clara, como el título de una ventana Aero. Todo sigue siendo CSS puro.

**Consecuencias:** El pie se lee como la taskbar de Vista/7 y hace juego con el header; los enlaces claros mantienen contraste sobre el vidrio oscuro. El gloss exige `position: relative`, `isolation: isolate` y `overflow: hidden` en los controles para recortarse a su radio. `TestAeroChrome` verifica el pie oscuro, los botones del footer, el gloss y las variables de ambos modos.


---

## ADR-46: Validación de mutaciones y navegación de comentarios

**Estado:** aceptada

**Contexto:** La revisión encontró un token CSRF anónimo compartido, consultas de comunidad y perfil que omitían bloqueos, mutaciones que podían usar una sesión o un reporte obsoletos, y enlaces a comentarios fuera de la ventana inicial.

**Decisión:**

- Validar el origen con `http.CrossOriginProtection` y vincular el token anónimo a un nonce aleatorio en una cookie de navegador. La cookie es `HttpOnly`, `SameSite=Lax` y usa prefijo `__Host-` bajo HTTPS. El HTML completo se sirve como privado y sin caché.
- Actualizar la contraseña o revocar sesiones con una escritura condicionada a la versión autenticada. Firmar la cookie con la versión que esa escritura produce.
- Validar el post, el padre y sus bloqueos en la misma transacción que inserta el comentario. Moderar contenido desde un reporte requiere que siga pendiente al abrir la transacción. Filtrar bloqueos antes de limitar las vistas previas de comunidad y sus rankings, y al consultar los comentarios de perfil.
- Paginar de a 500 comentarios visibles por post. `?comentario={id}#c{id}` resuelve la página según el orden de los comentarios visibles. Un script del detalle traduce los enlaces anteriores que solo contienen `#c{id}` cuando el ancla no está en la página.

**Consecuencias:** Las operaciones concurrentes de revocación que parten de una versión obsoleta reciben 409. El borrado desde un reporte ya resuelto devuelve 404. Los comentarios con un padre en otra página se muestran como raíces en esa página. Los enlaces nuevos se resuelven sin JavaScript.
