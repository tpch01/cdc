# Rediseño de cdc: feed, aportes y comunidades

Propuesta de diseño pendiente de implementación. Los diagramas expresan jerarquía y comportamiento, no medidas ni acabado definitivos. La interfaz actual sigue documentada en [diseño](design.md).

## Dirección

cdc combina la exploración por comunidades y el voto positivo/negativo con la visibilidad de los autores, los aportes y los rankings. El feed es el centro; los módulos laterales ayudan a descubrir contenido. La estética retro acompaña la estructura con listas densas, enlaces reconocibles y superficies simples, adaptadas a cada tema.

- Posts cortos y largos se mezclan en igualdad de condiciones. El tipo no altera el orden ni los rankings; cada tab conserva su criterio actual.
- Todo post pertenece a una comunidad. Los votos ▲ y ▼ y su cálculo de puntos se conservan.
- El título o texto, el autor y la comunidad preceden visualmente a las acciones secundarias.
- Los esquemas representan contenido de ejemplo, no datos ni rankings reales.

## Portada

### Escritorio

```text
cdc.   Inicio  Comunidades  Popular    [buscar          ] [publicar] [cuenta]
┌─ Tu espacio ──────┐ ┌─ Posts ─────────────────────────────┐ ┌─ Descubrir ───────┐
│ perfil            │ │ recientes · destacados · activos   │ │ Top usuarios       │
│ comunidades       │ │ · siguiendo                         │ │ 1. @ana     80 pts │
│ seguidas          │ ├─────────────────────────────────────┤ │ 2. @luz     60 pts │
│                   │ │ Una guía para reparar una radio     │ ├───────────────────┤
│                   │ │ @ana · #electrónica · hace 2 h      │ │ Comunidades       │
│                   │ │ Un resumen breve del aporte…         │ │ #electrónica      │
│                   │ │ ▲ 25 ▼  ·  8 comentarios  guardar  │ │ #música           │
│                   │ ├─────────────────────────────────────┤ ├───────────────────┤
│                   │ │ ¿Qué música escucharon hoy?          │ │ Posts destacados  │
│                   │ │ @luz · #música · hace 3 h           │ │ Título del post   │
│                   │ │ ▲ 8 ▼   ·  12 comentarios guardar  │ │ ver popular »     │
│                   │ └─────────────────────────────────────┘ └───────────────────┘
│                   │ [1] [2] [3] … [siguiente]              │
└───────────────────┘                                        
```

En una fila larga el título encabeza y puede seguirlo un fragmento del cuerpo; en una corta encabeza el propio texto. Ambos muestran autor enlazado, comunidad, fecha, votos y comentarios. Las acciones de guardar y ocultar se conservan para usuarios con sesión. La portada generada se muestra solo cuando la preferencia de imágenes lo permite; su tamaño definitivo se valida visualmente.

Los módulos deben nombrar su criterio real: el top de usuarios existente usa puntos acumulados, y las comunidades existentes se ordenan según los datos que ya las alimentan. Un módulo de posts destacados debe indicar su período si lo tiene y aplicar los filtros de visibilidad; no se debe llamar «esta semana» al orden histórico. Cuando no haya datos se muestra un estado vacío útil, sin inventar actividad. El historial reciente respeta la preferencia existente.

### Móvil

```text
cdc.  [buscar] [publicar] [cuenta]
Inicio · Comunidades · Popular
┌─ Posts ───────────────────────┐
│ recientes · destacados       │
│ activos · siguiendo           │
├───────────────────────────────┤
│ Una guía para reparar una     │
│ radio                         │
│ @ana · #electrónica · 2 h     │
│ Un resumen breve del aporte…  │
│ ▲ 25 ▼ · 8 comentarios      │
│ guardar · ocultar             │
├───────────────────────────────┤
│ ¿Qué música escucharon hoy?   │
│ @luz · #música · 3 h          │
│ ▲ 8 ▼ · 12 comentarios       │
└───────────────────────────────┘
[1] [2] [siguiente]
Tu espacio · Descubrir
```

El contenido y la paginación preceden a los módulos laterales. La navegación y los controles pueden envolver en varias líneas; no dependen de desplazamiento horizontal. «Siguiendo» y las acciones personales se muestran según el estado de sesión. Con rails desactivados no se pierde acceso a navegación, publicación ni búsqueda.

## Detalle del post

### Escritorio

```text
┌─ Aporte ─────────────────────────────────────┐ ┌─ Descubrir ───────┐
│ Una guía para reparar una radio              │ │ comunidad y       │
│ @ana · #electrónica · fecha · No.123         │ │ módulos del sitio │
│                                              │ │                   │
│ Cuerpo del post, con ancho cómodo de lectura │ │                   │
│ y párrafos que conservan el formato escrito.  │ │                   │
│                                              │ │                   │
│ ▲ 25 ▼ · guardar · responder · otras acciones│ │                   │
└──────────────────────────────────────────────┘ └───────────────────┘
Comentarios (8)
┌─ @luz · fecha · No.456 ──────────────────────┐
│ Comentario y respuestas anidadas             │
└──────────────────────────────────────────────┘
[paginación cuando corresponda]
[Escribir comentario                         ] [responder]
```

Para un post corto se omite el título y el texto aparece directamente debajo de los metadatos, en un bloque compacto. El largo y el corto conservan votos, guardado, edición y moderación según permisos. Los comentarios mantienen citas, anidación, enlaces y paginación existentes; para visitantes se ofrece ingresar para responder.

### Móvil

```text
┌───────────────────────────────┐
│ Una guía para reparar una     │
│ radio                         │
│ @ana · #electrónica · fecha   │
│ Cuerpo del post…              │
│ ▲ 25 ▼ · guardar · responder │
└───────────────────────────────┘
Comentarios (8)
@luz · fecha
Comentario y respuestas
[paginación]
[Escribir comentario           ]
[responder]
```

Los módulos laterales quedan después del contenido principal. Los controles y las respuestas anidadas se adaptan al ancho disponible sin recortar texto ni impedir la navegación por teclado.

## Publicación

### Escritorio

```text
┌─ Publicar ──────────────────────────────────────────────┐
│ Comunidad [seleccionar comunidad                    v] │
│ Tipo      (•) corto    ( ) largo                       │
│                                                         │
│ Título (solo largo) [                                 ] │
│ Contenido                                               │
│ [                                                     ] │
│ [                                                     ] │
│ corto: hasta 300 caracteres · largo: hasta 10.000      │
│                                             [publicar]  │
└─────────────────────────────────────────────────────────┘
```

Desde la portada, «publicar» lleva a un formulario con selección obligatoria de comunidad. Desde una comunidad se conserva el formulario contextual con esa comunidad preseleccionada. Los campos y ayudas cambian según el tipo; el largo exige título. Ante errores se informa qué corregir y se conservan comunidad, tipo y contenido. Sin sesión se invita a ingresar y se mantiene un destino de retorno seguro. El envío normal y las validaciones del servidor siguen funcionando sin JavaScript.

### Móvil

```text
┌─ Publicar ────────────────────┐
│ Comunidad                     │
│ [seleccionar comunidad    v] │
│ (•) corto     ( ) largo      │
│ Contenido                     │
│ [                           ] │
│ [                           ] │
│ hasta 300 caracteres          │
│ [publicar]                    │
└───────────────────────────────┘
```

Al elegir largo aparece el título y la ayuda correspondiente. Las etiquetas permanecen visibles y los mensajes de error quedan asociados a sus campos.

## Secuencia de implementación

1. **Portada y filas:** aplicar la jerarquía a los dos tipos, respetar pestañas, filtros, paginación, preferencias y acciones existentes. Comprobar todos los contextos que comparten la fila, incluidos perfil, guardados y ocultos.
2. **Detalle y publicación:** adaptar lectura, crear el acceso global con elección obligatoria de comunidad y conservar publicación contextual, validaciones y retorno sin JavaScript.
3. **Comunidades, perfiles y popular:** alinear jerarquía y criterios visibles sin eliminar vistas ni funcionalidades; aclarar el período de cada ranking.
4. **Acabado:** revisar temas y modos, densidad, tamaño de texto, imágenes, rails, estados vacíos, errores, accesibilidad y móvil. Actualizar README y documentación funcional al implementar.

Cada unidad se comprueba con datos demo, sesión y visitante, estados vacíos y errores, tamaños de pantalla y preferencias pertinentes. Verificar las acciones HTMX y su alternativa de formulario, filtros de bloqueos y ocultos, y que las consultas de nuevos módulos no introduzcan consultas por fila. Al completar cada unidad ejecutar las pruebas pertinentes y `make verify` antes de integrar.
