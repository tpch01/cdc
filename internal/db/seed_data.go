package db

import "cdc/internal/models"

// Contenido del dataset demo: un tablón chico pero vivo. Las fechas son
// relativas al arranque (días u horas atrás) y los votos se generan aparte, de
// forma determinista, para que puntos y rangos tengan variedad.

type demoUser struct {
	Username string
	Bio      string
	DaysAgo  int // antigüedad de la cuenta
	SeenMins int // minutos desde la última vez visto; 0 = hace instantes
}

var demoUsers = []demoUser{
	{"admin", "El fundador de esta movida. Modera con mano de hierro y cariño.", 60, 0},
	{"retro", "Todo tiempo pasado fue mejor. Colecciono CRT y revistas.", 55, 0},
	{"pixel", "Sprites de 16 colores o nada.", 50, 1},
	{"tecla", "Escribo código y errores en partes iguales.", 45, 0},
	{"dama", "Música, arte y damascos.", 40, 3},
	{"gato", "Miau. Dormí 18 horas, no me juzguen.", 35, 0},
	{"vinilo", "33 RPM, aguja nueva, café recalentado.", 30, 5},
	{"sprite", "Pixel art y game jams a las 3 AM.", 28, 2},
	{"kernel", "Compilo kernels por diversión.", 26, 0},
	{"anime", "Maratones de los 90 y openings que no envejecen.", 24, 6},
	{"libro", "Biblioteca pública, olor a papel viejo.", 20, 8},
	{"michi", "Gato con teclado. Perdón por los typos.", 18, 0},
	{"hornero", "Cocino y le saco fotos a la comida.", 14, 4},
	{"consola", "Arreglo consolas viejas en el garage.", 22, 1},
	{"mapa", "Busco lugares raros en mapas viejos.", 16, 7},
	{"bruma", "Fotografía analógica y caminatas largas.", 10, 12},
	{"tinto", "Leo todo, no digo nada.", 12, 30},
	{"sombra", "Cuenta de espectador profesional.", 8, 90},
}

type demoCommunity struct {
	Slug        string
	Name        string
	Description string
}

var demoCommunities = []demoCommunity{
	{"retro", "Retro", "CRT, cassettes y todo lo que no vuelve."},
	{"tecnologia", "Tecnología", "Hardware, gadgets y futuro inmediato."},
	{"programacion", "Programación", "Código, bugs y café."},
	{"videojuegos", "Videojuegos", "De 8 bits a lo que venga."},
	{"musica", "Música", "Discos, vinilos y ruido."},
	{"arte", "Arte", "Píxeles, pinceles y cartón."},
	{"anime", "Anime", "Series, openings y maratones."},
	{"libros", "Libros", "Lo que estamos leyendo."},
	{"cocina", "Cocina", "Recetas y desastres de cocina."},
}

type demoPost struct {
	Author    string
	Community string
	Kind      models.PostKind
	Title     string
	Content   string
	HoursAgo  int
	Edited    bool
}

// Orden de demoPosts: 6 de retro, 5 de tecnologia, 7 de programacion, 6 de
// videojuegos, 6 de musica, 5 de arte, 5 de anime, 5 de libros y 5 de cocina.
// Los comentarios y avisos referencian este orden por índice.
var demoPosts = []demoPost{
	// retro
	{"retro", "retro", models.KindLong, "Mi CRT volvió a casa",
		"Después de años en un altillo, rescaté el monitor de tubo de 15 pulgadas. Lo conecté por VGA, calibré los colores y no hay panel que se le acerque: los negros son negros y el movimiento se ve limpio.\n\n> si no pesara catorce kilos lo llevo a todos lados", 120, false},
	{"pixel", "retro", models.KindShort, "",
		"Los cassettes suenan mejor con el ruido incluido.", 100, false},
	{"consola", "retro", models.KindLong, "Guía: revivir una consola de los 90",
		"Limpieza de contactos con alcohol isopropílico, capacitores nuevos si están hinchados y paciencia. El ochenta por ciento de las consolas que llegan muertas reviven solo con eso.\n\n> no la enchufes antes de revisar la fuente", 90, false},
	{"tecla", "retro", models.KindShort, "",
		"¿Alguien más guarda los manuales en papel? Los PDF no huelen a nada.", 72, false},
	{"mapa", "retro", models.KindShort, "",
		"Encontré un diskette con saves de 1997. Todavía no me animo a ver qué hay adentro.", 60, false},
	{"retro", "retro", models.KindLong, "Las revistas de computación eran el internet de antes",
		"Hojas de trucos, cartas al editor, publicidad de placas que nunca ibas a comprar. Aprendí más de hardware leyendo esas revistas que en cualquier curso.\n\n> y el correo del lector era el foro", 30, true},

	// tecnologia
	{"kernel", "tecnologia", models.KindLong, "SSD, TRIM y por qué tu disco viejo se arrastra",
		"Un SSD sin TRIM se degrada escribiendo: el controlador no sabe qué bloques están libres y copia de más. En Linux alcanza con el timer de systemd; en Windows ya lo hace el sistema. Si tu equipo tiene años, revisalo: se nota.\n\n> y no, no hace falta desfragmentar un SSD", 96, false},
	{"tecla", "tecnologia", models.KindShort, "",
		"El mejor upgrade sigue siendo RAM y un SSD. Discutible, pero cierto.", 80, false},
	{"consola", "tecnologia", models.KindShort, "",
		"Mi router viejo ahora es servidor de archivos. No lo jubilo.", 55, false},
	{"admin", "tecnologia", models.KindLong, "Un servidor casero que no hace ruido",
		"Mini PC de bajo consumo, un SSD y un ventilador que no se escucha. Corre el tablón, las copias y un par de servicios. Lo importante: medir el consumo antes de comprar, no después.\n\n> la factura de luz también es un requisito", 40, false},
	{"tecla", "tecnologia", models.KindShort, "",
		"¿Un cargador de 65W para todo? Por fin.", 12, false},

	// programacion
	{"tecla", "programacion", models.KindLong, "Go vs Python para un sitio liviano",
		"Después de este proyecto no vuelvo atrás: un binario de 15 MB, cero dependencias de runtime y arranque instantáneo. Para una página así, no hace falta más.", 110, false},
	{"kernel", "programacion", models.KindShort, "",
		"SQLite no necesita permiso para ser genial.", 88, false},
	{"tecla", "programacion", models.KindLong, "Índices y WAL: lo que aprendí",
		"Nunca más una app sin índices explícitos. EXPLAIN QUERY PLAN debería ser obligatorio en el code review. Y WAL hace que SQLite vuele.", 50, false},
	{"sprite", "programacion", models.KindShort, "",
		"El bug no era el compilador. Nunca es el compilador.", 36, false},
	{"libro", "programacion", models.KindShort, "",
		"Code review: si no lo podés explicar en una frase, sobra.", 20, false},
	{"kernel", "programacion", models.KindLong, "Un binario, cero dependencias",
		"Empaquetar templates, CSS y JS con embed y firmar todo con un solo `go build`. El deploy es copiar un archivo y reiniciar. Menos piezas, menos cosas que se rompen a las 3 AM.", 8, false},
	{"tecla", "programacion", models.KindLong, "Nombres: el problema difícil de la computación",
		"Hay dos problemas difíciles en esto: la invalidación de caché, los nombres y los errores por uno. Un nombre bueno ahorra un comentario; uno malo pide tres.\n\n> si necesitás explicarlo en el nombre, capaz la función hace demasiado", 22, false},

	// videojuegos
	{"sprite", "videojuegos", models.KindLong, "Terminé el sprite de mi juego. 16 colores, como debe ser.",
		"Quedó redondo: contorno de un píxel, sombra dura y nada de degradados. Ahora toca animar el caminar, que es donde siempre se complica.\n\n> el truco es exagerar el rebote del cuerpo", 105, false},
	{"pixel", "videojuegos", models.KindShort, "",
		"Las peleas se ganan en el frame uno.", 92, false},
	{"anime", "videojuegos", models.KindShort, "",
		"Rejugando el clásico de plataformas del 94. Los saltos eran crueles y por eso los amamos.", 70, false},
	{"gato", "videojuegos", models.KindShort, "",
		"Perdí la partida por mirar el minimapa. Miau.", 44, false},
	{"sprite", "videojuegos", models.KindLong, "Game jam de 48 horas: qué aprendí",
		"Alcance corto, una mecánica y nada más. Dormir cuatro horas también es parte del plan: el código de las 5 AM siempre se borra.\n\n> el arte feo a tiempo vale más que el arte lindo que no llega", 26, false},
	{"consola", "videojuegos", models.KindShort, "",
		"El modo difícil no es difícil: es el modo original.", 6, false},

	// musica
	{"dama", "musica", models.KindLong, "Los mejores discos de 1979",
		"Una lista que no te podés perder: Unknown Pleasures, Highway to Hell, The Wall. La época dorada del vinilo.", 100, false},
	{"vinilo", "musica", models.KindLong, "La aguja correcta para tu púa",
		"Cónica para vinilos gastados, elíptica para discos impecables. Si la aguja salta en el mismo surco, revisá el peso antes de culpar al disco.\n\n> y limpiá el disco, siempre", 76, false},
	{"dama", "musica", models.KindShort, "",
		"El damasco es el color más infravalorado.", 58, false},
	{"vinilo", "musica", models.KindShort, "",
		"Compré un disco por la portada. No me arrepiento.", 34, false},
	{"anime", "musica", models.KindShort, "",
		"Los openings de los 90 son himnos. No acepto discusión.", 18, false},
	{"gato", "musica", models.KindShort, "",
		"miau miau miau", 4, false},

	// arte
	{"pixel", "arte", models.KindLong, "Pixel art en la terminal",
		"Con caracteres bloque se puede hacer de todo: sprites, mapas y hasta animaciones. Lo único que necesitás es paciencia y una buena fuente mono.", 98, false},
	{"sprite", "arte", models.KindShort, "",
		"Paleta limitada, mente abierta.", 64, false},
	{"bruma", "arte", models.KindShort, "",
		"Sacar fotos en analógico te obliga a mirar dos veces.", 42, false},
	{"dama", "arte", models.KindShort, "",
		"El collage es paciencia con tijera.", 22, false},
	{"pixel", "arte", models.KindLong, "Dithering: el truco que salvó a los 8 bits",
		"Cuando la paleta no alcanza, se mezcla a mano: puntos alternados que el ojo lee como un color nuevo. Sigue vigente en pantallas chicas.\n\n> el patrón correcto es el que no se ve", 10, false},

	// anime
	{"anime", "anime", models.KindLong, "Maratón de los 90: por dónde empezar",
		"Elegí tres series cortas, una de cada género, y no leas nada antes. La mitad de la gracia era llegar sin spoilers ni rankings.\n\n> y en lo posible, audio original con subtítulos", 94, false},
	{"michi", "anime", models.KindShort, "",
		"El gato del protagonista siempre sabe más que el protagonista.", 66, false},
	{"anime", "anime", models.KindShort, "",
		"Opening en loop toda la mañana. Productividad: cero.", 38, false},
	{"gato", "anime", models.KindShort, "",
		"Los gatos en la animación están bien dibujados o no están.", 16, false},
	{"bruma", "anime", models.KindShort, "",
		"Los fondos pintados a mano merecen un museo.", 5, false},

	// libros
	{"libro", "libros", models.KindLong, "Tres libros cortos para volver a leer",
		"Menos de doscientas páginas cada uno, de esos que se leen en dos tardes. Volver a leer seguido es más fácil si el libro no te intimida.\n\n> el hábito se arma con libros cortos", 86, false},
	{"libro", "libros", models.KindShort, "",
		"Terminé uno de 600 páginas. Mi espalda no perdona.", 62, false},
	{"michi", "libros", models.KindShort, "",
		"Empecé a leer y el gato se sentó encima. Fin del capítulo.", 30, false},
	{"dama", "libros", models.KindShort, "",
		"Subrayar con lápiz es un acto de amor.", 14, false},
	{"tecla", "libros", models.KindShort, "",
		"Manual técnico como lectura de placer. Suena raro, funciona.", 3, false},

	// cocina
	{"hornero", "cocina", models.KindLong, "Pan de campo: masa madre sin drama",
		"Harina, agua, sal y tiempo. El secreto no es la fuerza, es esperar: fermentación larga en la heladera y horno bien caliente con una fuente de agua abajo.\n\n> si la masa se pega, no agregues harina: mojate las manos", 78, true},
	{"hornero", "cocina", models.KindShort, "",
		"El secreto del guiso es no apurarlo.", 56, false},
	{"michi", "cocina", models.KindShort, "",
		"Dejé la masa cerca del gato. Error.", 28, false},
	{"bruma", "cocina", models.KindShort, "",
		"La cocina con buena luz hace que todo salga mejor.", 11, false},
	{"hornero", "cocina", models.KindLong, "Tres desastres y una receta que salió bien",
		"El primero se quemó, al segundo le faltó sal y el tercero quedó crudo en el centro. El cuarto salió bien y no tengo idea de qué hice distinto.\n\n> anotá siempre lo que hacés, incluso cuando sale mal", 2, false},
}

type demoComment struct {
	Post     int // índice en demoPosts
	Author   string
	Parent   int // índice en demoComments; -1 = raíz
	Quote    bool
	Body     string
	HoursAgo int
}

var demoComments = []demoComment{
	// Mi CRT volvió a casa (0)
	{0, "gato", -1, false, "Ese monitor pesa más que mi dignidad, pero los negros no tienen comparación.", 118},
	{0, "tecla", -1, false, "¿Qué usaste para calibrar? Yo nunca le encontré la vuelta.", 116},
	{0, "retro", 1, true, "un patrón de barras y paciencia. El contraste quedó en 80 y el brillo apenas arriba.", 114},
	{0, "pixel", -1, false, "Los CRT tienen un blur que ningún filtro imita bien.", 112},
	{0, "consola", -1, false, "Guardalo con cariño: cada año quedan menos.", 110},
	{0, "sprite", 3, true, "el blur del tubo es parte del arte, no un defecto.", 108},
	// Cassettes (1)
	{1, "vinilo", -1, false, "El hiss es el sello de la época.", 96},
	{1, "dama", -1, false, "Tengo cassettes grabados de la radio. Suenan horrible y los quiero igual.", 94},
	// Guía consola (2)
	{2, "mapa", -1, false, "¿Alcohol isopropílico de farmacia sirve?", 88},
	{2, "consola", 8, true, "sirve, pero buscá el de 99%. El de 70% deja humedad.", 86},
	{2, "sprite", -1, false, "Los capacitores hinchados se ven a simple vista, no hace falta tester.", 84},
	// Manuales (3)
	{3, "libro", -1, false, "Tengo el manual de una impresora de 1993. Es más útil que cualquier PDF.", 70},
	// Diskette (4)
	{4, "tecla", -1, false, "Copialo antes de abrirlo: los diskettes se degradan.", 58},
	{4, "mapa", 12, true, "buena idea. Primero voy a hacer una imagen del disco.", 56},
	// Revistas (5)
	{5, "admin", -1, false, "El correo del lector era el mejor lugar del mundo.", 28},
	// SSD (6)
	{6, "tecla", -1, false, "Confirmo: activé TRIM y el equipo revivió.", 94},
	{6, "kernel", 15, true, "y si el disco ya está muy gastado, no hay TRIM que lo salve.", 92},
	{6, "admin", -1, false, "¿Sirve en un equipo de 2012?", 90},
	{6, "kernel", 17, true, "sirve, siempre que el controlador soporte AHCI.", 88},
	// Router (8)
	{8, "kernel", -1, false, "¿Qué firmware le pusiste?", 52},
	{8, "consola", 19, true, "el de fábrica con un servicio mínimo. Menos es más.", 50},
	// Servidor casero (9)
	{9, "tecla", -1, false, "¿Cuánto consume?", 38},
	{9, "admin", 21, true, "ocho watts en reposo, medido con un medidor de enchufe.", 36},
	// Cargador (10)
	{10, "bruma", -1, false, "Un cargador para todo cambió mi mochila.", 10},
	// Go vs Python (11)
	{11, "admin", -1, false, "Coincido: un binario solo, sin runtime.", 108},
	{11, "kernel", -1, false, "El arranque instantáneo es lo que más se nota.", 106},
	{11, "tecla", 25, true, "y el deploy es copiar un archivo.", 104},
	{11, "libro", -1, false, "¿Y para scripts chicos no es más cómodo Python?", 100},
	{11, "tecla", 27, true, "para scripts sí. Para un servicio, no lo dudo.", 98},
	// SQLite (12)
	{12, "tecla", -1, false, "El archivo único es una feature, no una limitación.", 84},
	{12, "kernel", -1, false, "Con WAL y un solo escritor aguanta mucho más de lo que parece.", 82},
	// Índices (13)
	{13, "admin", -1, false, "EXPLAIN QUERY PLAN en el review debería ser regla.", 48},
	{13, "kernel", -1, false, "El índice que no se usa también cuesta: se mantiene en cada escritura.", 46},
	{13, "tecla", 32, true, "eso me costó entenderlo: menos índices, mejores.", 44},
	{13, "sprite", -1, false, "Guardado para leerlo con café.", 40},
	// Bug (14)
	{14, "tecla", -1, false, "Siempre es el estado que no inicializaste.", 34},
	// Code review (15)
	{15, "kernel", -1, false, "Una frase o no se entiende.", 18},
	// Un binario (16)
	{16, "tecla", -1, false, "El deploy más aburrido es el mejor deploy.", 6},
	// Sprite (18)
	{18, "pixel", -1, false, "¿Compartís la paleta?", 102},
	{18, "sprite", 38, true, "la subo cuando termine el menú. Son 16 colores fijos.", 100},
	{18, "gato", -1, false, "16 colores y aun así se ve mejor que muchos juegos nuevos.", 98},
	// Peleas (19)
	{19, "sprite", -1, false, "El frame uno decide todo.", 90},
	// Plataformas (20)
	{20, "consola", -1, false, "Los saltos eran crueles pero justos.", 68},
	// Minimapa (21)
	{21, "michi", -1, false, "El minimapa siempre gana.", 42},
	// Game jam (22)
	{22, "pixel", -1, false, "El alcance es lo primero que se rompe.", 24},
	{22, "sprite", 44, true, "por eso esta vez hice un juego de un solo botón.", 22},
	// Discos 1979 (24)
	{24, "vinilo", -1, false, "Falta uno: el de la tapa azul.", 96},
	{24, "dama", 46, true, "tenés razón, me lo guardé para la parte dos.", 94},
	{24, "anime", -1, false, "Ese año no tuvo un solo disco malo.", 92},
	{24, "gato", -1, false, "Puse el disco y el gato se durmió. Crítica honesta.", 90},
	// Aguja (25)
	{25, "dama", -1, false, "El peso correcto es lo que más se ignora.", 74},
	{25, "vinilo", 50, true, "y el anti-skate, que nadie toca nunca.", 72},
	// Portada (27)
	{27, "bruma", -1, false, "Las portadas eran parte del disco.", 32},
	// Pixel art en la terminal (30)
	{30, "sprite", -1, false, "Con la fuente correcta se ve increíble.", 96},
	{30, "tecla", -1, false, "Esto corre en cualquier terminal, hasta por SSH.", 94},
	{30, "pixel", 54, true, "por SSH también, sí. Lo probé en el servidor.", 92},
	// Analógico (32)
	{32, "pixel", -1, false, "Menos fotos, mejores fotos.", 40},
	// Dithering (34)
	{34, "sprite", -1, false, "El patrón que no se ve es el que funciona.", 8},
	// Maratón (35)
	{35, "michi", -1, false, "Tres series y una semana: anotado.", 92},
	{35, "anime", 58, true, "y nada de wikis antes de terminar.", 90},
	// Gato protagonista (36)
	{36, "gato", -1, false, "Obvio.", 64},
	// Tres libros cortos (40)
	{40, "michi", -1, false, "¿Cuáles? Necesito uno para el colectivo.", 84},
	{40, "libro", 61, true, "cualquiera de los tres del final del post. El más corto tiene 90 páginas.", 82},
	{40, "dama", -1, false, "Volver a leer seguido es el objetivo, no la cantidad.", 80},
	// 600 páginas (41)
	{41, "tecla", -1, false, "¿Valió la pena?", 60},
	{41, "libro", 64, true, "sí, pero lo leí en tres meses.", 58},
	// Gato encima (42)
	{42, "gato", -1, false, "No veo el problema.", 28},
	// Pan de campo (45)
	{45, "michi", -1, false, "¿Se puede hacer sin heladera?", 76},
	{45, "hornero", 67, true, "se puede, pero fermenta más rápido y cambia el sabor.", 74},
	{45, "bruma", -1, false, "La fuente de agua abajo es el truco que me faltaba.", 72},
	{45, "dama", -1, false, "Hice la receta y salió. Gracias.", 70},
	// Guiso (46)
	{46, "libro", -1, false, "El guiso del domingo no se negocia.", 54},
	// Masa y gato (47)
	{47, "hornero", -1, false, "El gato no tiene la culpa de nada.", 26},
	// Tres desastres (49)
	{49, "libro", -1, false, "La parte de anotar es la que más sirve.", 1},
}

type demoMessage struct {
	From, To string
	Body     string
	HoursAgo int
	Read     bool
}

var demoMessages = []demoMessage{
	{"retro", "admin", "¿viste el post de índices? me voló la cabeza", 6, true},
	{"admin", "retro", "sí, lo guardé para leerlo de nuevo", 5, true},
	{"tecla", "kernel", "¿me pasás el snippet del timer de TRIM?", 4, true},
	{"kernel", "tecla", "te lo dejo en un paste cuando llegue a casa", 3, true},
	{"kernel", "tecla", "ahí va: revisá el timer de systemd", 2, false},
	{"dama", "vinilo", "el disco de la tapa azul lo tengo yo", 8, false},
	{"vinilo", "dama", "¿lo traés el sábado?", 7, true},
	{"bruma", "hornero", "la receta del pan salió bien, gracias", 1, false},
	{"consola", "admin", "te dejé una consola en el garage para el museo", 3, false},
}

type demoNotification struct {
	User, Actor string
	Kind        models.NotificationKind
	Post        int // índice en demoPosts; -1 si no aplica
	Comment     int // índice en demoComments; -1 si no aplica
	HoursAgo    int
	Read        bool
}

var demoNotifications = []demoNotification{
	{"admin", "retro", models.NotifyPostVote, 9, -1, 37, false},
	{"admin", "tecla", models.NotifyPostVote, 9, -1, 36, true},
	{"admin", "tecla", models.NotifyComment, 9, 21, 35, false},
	{"tecla", "admin", models.NotifyReply, 9, 22, 34, true},
	{"admin", "retro", models.NotifyFollow, -1, -1, 30, false},
	{"tecla", "kernel", models.NotifyPostVote, 11, -1, 100, false},
	{"tecla", "admin", models.NotifyComment, 11, 24, 99, false},
	{"admin", "kernel", models.NotifyCommentVote, 13, 31, 47, false},
	{"retro", "consola", models.NotifyComment, 0, 4, 109, true},
	{"dama", "vinilo", models.NotifyPostVote, 24, -1, 95, false},
	{"hornero", "bruma", models.NotifyComment, 45, 69, 71, false},
}

type demoReport struct {
	Reporter string
	Post     int // índice en demoPosts; -1 si no aplica
	Comment  int // índice en demoComments; -1 si no aplica
	Reason   string
	HoursAgo int
}

var demoReports = []demoReport{
	{"tinto", 20, -1, "spam repetido en varias comunidades", 20},
	{"sombra", -1, 43, "comentario fuera de lugar", 12},
	{"libro", 10, -1, "duplicado de otro post", 4},
}
