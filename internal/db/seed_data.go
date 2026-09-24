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
// Los comentarios y avisos referencian este orden por índice. Los largos
// llevan varios párrafos, greentext y algún quotelink: es lo que se ve al
// abrir el detalle.
var demoPosts = []demoPost{
	// retro
	{"retro", "retro", models.KindLong, "Mi CRT volvió a casa",
		"Después de años en un altillo, rescaté el monitor de tubo de 15 pulgadas. Lo conecté por VGA, calibré los colores y no hay panel que se le acerque: los negros son negros y el movimiento se ve limpio.\n\nEl tubo venía con la carcasa amarillenta y una mancha verde en la esquina inferior. La mancha se fue sola con el uso (era magnetización) y la carcasa la limpié con agua y jabón neutro, sin cloro, que se come el plástico.\n\nCalibración, en corto:\n\n1. Brillo bien bajo y contraste alto; después ajustá el negro con un patrón de barras.\n2. Temperatura de color en 6500K para trabajar de día.\n3. Si la imagen tiembla, revisá el cable antes de tocar el menú de servicio.\n\nLo que nadie te dice: pesa catorce kilos, calienta como una estufa y hace un silbido apenas audible que el cerebro ignora después de una hora. Para jugar en 4:3 y mirar películas viejas, no hay comparación.\n\n> si no pesara catorce kilos lo llevo a todos lados\n\nEl siguiente paso es conseguir un cable SCART decente para la consola. Acepto recomendaciones.", 120, false},
	{"pixel", "retro", models.KindShort, "",
		"Los cassettes suenan mejor con el ruido incluido.", 100, false},
	{"consola", "retro", models.KindLong, "Guía: revivir una consola de los 90",
		"Me llegó una consola de 1994 que no encendía y salió andando en una tarde. Lo que hice, en orden:\n\n1. Abrir y mirar. Antes de tocar nada, buscá capacitores hinchados, quemaduras o pistas cortadas. Una foto del interior te salva al armar.\n2. Limpiar los contactos del cartucho y de la ranura con alcohol isopropílico y un cotonete. La mitad de las consolas \"muertas\" solo tienen la ranura sucia.\n3. Revisar la fuente. Si es externa, medí el voltaje con carga; muchas fallan en el arranque y no en vacío.\n4. Reflow de soldaduras frías en el conector de alimentación: con el tiempo se rajan y hacen falso contacto.\n\n> no la enchufes antes de revisar la fuente\n\nSi enciende pero no da imagen, probá con otro cable y otra tele antes de culpar al chip de video. Y si no tenés tester, no improvises con la fuente: ahí conviene llevarla a alguien que sepa.\n\nCon paciencia, el ochenta por ciento revive. La mía quedó con la luz de encendido original y el lector un poco ruidoso, pero funciona.", 90, false},
	{"tecla", "retro", models.KindShort, "",
		"¿Alguien más guarda los manuales en papel? Los PDF no huelen a nada.", 72, false},
	{"mapa", "retro", models.KindShort, "",
		"Encontré un diskette con saves de 1997. Todavía no me animo a ver qué hay adentro.", 60, false},
	{"retro", "retro", models.KindLong, "Las revistas de computación eran el internet de antes",
		"Hojas de trucos, cartas al editor, publicidad de placas que nunca ibas a comprar. Aprendí más de hardware leyendo esas revistas que en cualquier curso.\n\nEran el foro, el buscador y la red social, todo en papel y con un mes de latencia. Escribías una carta, esperabas la edición siguiente y a veces te contestaba alguien del otro lado del país. La paciencia era parte del formato.\n\nLo que se perdió con el cambio:\n\n1. El filtro de la edición: lo que llegaba a la revista solía estar chequeado.\n2. El archivo físico: una colección de revistas es una base de datos que no depende de ninguna nube.\n3. La publicidad honesta: un monitor de 14 pulgadas y su precio, sin \"consulte condiciones\".\n\n> y el correo del lector era el foro\n\nTodavía tengo una pila en el placard. Cada tanto saco una al azar y siempre termino aprendiendo algo.", 30, true},

	// tecnologia
	{"kernel", "tecnologia", models.KindLong, "SSD, TRIM y por qué tu disco viejo se arrastra",
		"Un SSD sin TRIM se degrada escribiendo: cuando borrás un archivo, el sistema marca las páginas como libres, pero el disco no lo sabe hasta que le avisás. Sin ese aviso, el controlador copia bloques que ya no sirven y el rendimiento se cae con los meses.\n\nCómo revisarlo, según el sistema:\n\n1. Linux: `systemctl status fstrim.timer`. Si está inactivo, `sudo systemctl enable --now fstrim.timer` y listo. A mano, `sudo fstrim -av` te dice cuánto libera.\n2. Windows: ya lo hace solo en NTFS. Si tenés un disco de otra marca con su utilidad, corré el \"optimize\" una vez y olvidate.\n3. macOS: no hay comando; el sistema se encarga.\n\n> y no, no hace falta desfragmentar un SSD\n\nSeñales de que el disco está sufriendo: escrituras que se arrastran, el ventilador sube sin motivo y los tiempos de arranque empeoran. Ojo: un disco muy gastado no revive con TRIM; ahí ya es cambiar la unidad.\n\nEn equipos de 2012 o anteriores, revisá que el controlador esté en AHCI antes de tocar nada. En IDE no hay TRIM que valga.", 96, false},
	{"tecla", "tecnologia", models.KindShort, "",
		"El mejor upgrade sigue siendo RAM y un SSD. Discutible, pero cierto.", 80, false},
	{"consola", "tecnologia", models.KindShort, "",
		"Mi router viejo ahora es servidor de archivos. No lo jubilo.", 55, false},
	{"admin", "tecnologia", models.KindLong, "Un servidor casero que no hace ruido",
		"El objetivo no era potencia, era silencio. Un mini PC de bajo consumo, un SSD y un ventilador grande girando lento hacen menos ruido que el router de la esquina.\n\nQué corre: el tablón, una copia diaria de la base, un par de servicios y nada más. Cada servicio extra es una cosa más que se rompe a las 3 AM.\n\nConsumo medido con un medidor de enchufe: ocho watts en reposo y veinticinco a full. Traducido: menos que una lámpara encendida todo el día.\n\n> la factura de luz también es un requisito\n\nCopias: la base SQLite se copia con `sqlite3 .backup` o con el servicio detenido, nunca con `cp` a mano y el proceso escribiendo. Un cron, un archivo con fecha y a dormir.\n\nLo que no haría de nuevo: comprar el gabinete más chico. El silencio se paga con espacio para un ventilador grande.", 40, false},
	{"tecla", "tecnologia", models.KindShort, "",
		"¿Un cargador de 65W para todo? Por fin.", 12, false},

	// programacion
	{"tecla", "programacion", models.KindLong, "Go vs Python para un sitio liviano",
		"Después de este proyecto no vuelvo atrás: un binario de 15 MB, cero dependencias de runtime y arranque instantáneo. Para una página así, no hace falta más.\n\nEl contexto: un tablón con SQLite, templates server-side y HTMX. Nada de Node, nada de contenedores de 300 MB. El deploy es copiar un archivo y reiniciar un servicio.\n\nLo que me convenció:\n\n1. Arranque en milisegundos, incluso en una máquina modesta.\n2. Un solo artefacto: templates, CSS y JS van embebidos con `embed`. No hay \"¿y este archivo de dónde salió?\".\n3. El tipado te encuentra los errores de refactor antes de que los encuentre el usuario.\n4. `go test` con la biblioteca estándar alcanza; no hay que armar un entorno.\n\nLo que extraño de Python: la REPL para probar una idea en treinta segundos y la cantidad de bibliotecas para cualquier cosa rara. Para un servicio que tiene que estar arriba y no sorprender, no hay discusión.\n\n> el mejor lenguaje es el que te deja dormir tranquilo", 110, false},
	{"kernel", "programacion", models.KindShort, "",
		"SQLite no necesita permiso para ser genial.", 88, false},
	{"tecla", "programacion", models.KindLong, "Índices y WAL: lo que aprendí",
		"Nunca más una app sin índices explícitos. EXPLAIN QUERY PLAN debería ser obligatorio en el code review.\n\nTres cosas que me costaron tiempo real:\n\n1. El índice que no se usa también cuesta: se mantiene en cada escritura. Un índice de más hace lentas las altas y no acelera nada.\n2. El orden de las columnas en un índice compuesto importa. `(user_id, created_at)` sirve para listar por usuario y por fecha; `(created_at, user_id)` no sirve para lo primero.\n3. Las consultas con `LIKE '%algo%'` no usan índice. Si la búsqueda es difusa, o normalizás el texto en otra columna o asumís el costo.\n\nWAL es el modo de diario que permite leer mientras se escribe. En una app con un solo escritor y muchas lecturas, cambia la vida. El costo es un archivo `-wal` que hay que dejar crecer con cuidado y checkpointear cada tanto.\n\n> medí antes de optimizar, pero medí siempre\n\nY si el plan dice SCAN en una tabla que crece, arreglalo hoy: mañana es un incidente.", 50, false},
	{"sprite", "programacion", models.KindShort, "",
		"El bug no era el compilador. Nunca es el compilador.", 36, false},
	{"libro", "programacion", models.KindShort, "",
		"Code review: si no lo podés explicar en una frase, sobra.", 20, false},
	{"kernel", "programacion", models.KindLong, "Un binario, cero dependencias",
		"Empaquetar templates, CSS y JS con embed y firmar todo con un solo `go build`. El deploy es copiar un archivo y reiniciar.\n\nPor qué me gusta:\n\n1. No hay pasos de instalación que se desincronicen: si el binario arranca, tiene todo lo que necesita.\n2. Las versiones quedan atadas: el CSS y el HTML que van juntos viajan juntos.\n3. El rollback es volver al archivo anterior. Nada de migrar dependencias hacia atrás.\n\nEl costo: cada cambio de CSS pide recompilar. Se compensa con un `make` que corre en segundos, y con la tranquilidad de que producción no tiene nada que no esté en el repo.\n\n> menos piezas, menos cosas que se rompen a las 3 AM", 8, false},
	{"tecla", "programacion", models.KindLong, "Nombres: el problema difícil de la computación",
		"Hay dos problemas difíciles en esto: la invalidación de caché, los nombres y los errores por uno. Un nombre bueno ahorra un comentario; uno malo pide tres.\n\nLo que aprendí a base de renombrar:\n\n1. El nombre tiene que decir qué devuelve o qué hace, no cómo. `usuariosActivos()` se entiende; `filtrarTabla()` no.\n2. Si necesitás un comentario para explicar el nombre, el nombre está mal.\n3. Los nombres largos no son un problema; los ambiguos sí. `config` puede ser cualquier cosa; `configServidor` no.\n4. Evitá las abreviaturas que solo entiende el que las escribió.\n\n> si necesitás explicarlo en el nombre, capaz la función hace demasiado\n\nEl test que me sirve: leer el nombre en voz alta dentro de una frase. \"Traigo los usuarios activos\" se dice; \"ejecuto el filtro de la tabla\" no dice nada.", 22, false},

	// videojuegos
	{"sprite", "videojuegos", models.KindLong, "Terminé el sprite de mi juego. 16 colores, como debe ser.",
		"Quedó redondo: contorno de un píxel, sombra dura y nada de degradados. Ahora toca animar el caminar, que es donde siempre se complica.\n\nEl proceso, por si le sirve a alguien:\n\n1. Dibujé la silueta en negro puro y la miré en tamaño real y al 400%. Si a tamaño real no se entiende, no hay detalle que lo salve.\n2. Elegí la paleta de 16 colores antes de pintar, con tres tonos por familia (base, sombra, luz) y dos para la piel.\n3. Contorno de un píxel, sin excepciones. El contorno de dos píxeles hace que todo se vea blando.\n4. Sombra dura, siempre del mismo lado, según una luz que definí al principio y respeté hasta el final.\n\n> el truco es exagerar el rebote del cuerpo\n\nLo que sigue: el caminar de cuatro frames y después el ataque. Prometo compartir la paleta cuando termine el menú.", 105, false},
	{"pixel", "videojuegos", models.KindShort, "",
		"Las peleas se ganan en el frame uno.", 92, false},
	{"anime", "videojuegos", models.KindShort, "",
		"Rejugando el clásico de plataformas del 94. Los saltos eran crueles y por eso los amamos.", 70, false},
	{"gato", "videojuegos", models.KindShort, "",
		"Perdí la partida por mirar el minimapa. Miau.", 44, false},
	{"sprite", "videojuegos", models.KindLong, "Game jam de 48 horas: qué aprendí",
		"Alcance corto, una mecánica y nada más. Dormir cuatro horas también es parte del plan: el código de las 5 AM siempre se borra.\n\nLo que hice bien: definir la mecánica en la primera hora, hacer un prototipo feo el primer día y recién el segundo dedicarlo a que se vea lindo.\n\n> el arte feo a tiempo vale más que el arte lindo que no llega\n\nLo que hice mal: elegir un género que no domino, subestimar el menú (siempre lleva más de lo que parece) y no probar con alguien ajeno antes de entregar. Los tres se arreglan con la misma regla: recortar.\n\nSi van a una jam, lleven comida, una lista de tareas escrita y un compañero que les diga \"no, eso no entra\". Y duerman: el juego no vale un burnout.", 26, false},
	{"consola", "videojuegos", models.KindShort, "",
		"El modo difícil no es difícil: es el modo original.", 6, false},

	// musica
	{"dama", "musica", models.KindLong, "Los mejores discos de 1979",
		"Una lista que no te podés perder: Unknown Pleasures, Highway to Hell, The Wall. La época dorada del vinilo.\n\n1979 fue el año en que el punk se cansó de ser punk y el rock empezó a mirar para otro lado. La lista, con por qué:\n\n1. Unknown Pleasures: la tapa ya es un manifiesto y suena a ciudad de noche.\n2. Highway to Hell: el disco más divertido de la lista, y el último de la banda en su formación clásica.\n3. The Wall: doble, ambicioso y con partes que envejecieron mejor que otras. Se escucha entero una vez y después por partes.\n\n> la lista sigue abierta, acepto agregados\n\nSi tienen que elegir uno para empezar, empiecen por el segundo: es el más fácil de querer a la primera escucha.", 100, false},
	{"vinilo", "musica", models.KindLong, "La aguja correcta para tu púa",
		"Cónica para vinilos gastados, elíptica para discos impecables. Si la aguja salta en el mismo surco, revisá el peso antes de culpar al disco.\n\nLo básico, en orden:\n\n1. Peso de seguimiento: el que pide el fabricante de la cápsula, ni más ni menos. Un gramo de más arruina el surco de a poco.\n2. Anti-skate: que la aguja no se vaya hacia adentro cuando la soltás. Se ajusta con un disco liso y paciencia.\n3. Limpieza: cepillo de carbón para el polvo seco y paño con solución para la grasa. La aguja se limpia con la misma brocha, de atrás hacia adelante.\n\n> y limpiá el disco, siempre\n\nCambiar la aguja es barato comparado con cambiar los discos. Si no sabés cuándo se cambió, cambiala: son unas horas de escucha y te ahorra un surco gastado para siempre.", 76, false},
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
		"Con caracteres bloque se puede hacer de todo: sprites, mapas y hasta animaciones. Lo único que necesitás es paciencia y una buena fuente mono.\n\nEl truco es que cada celda de la terminal es un \"píxel\" de dos colores: fondo y frente. Con `▀` (medio bloque) pintás dos píxeles verticales en una sola celda, y ahí la resolución se duplica. Con `▄` y `█` jugás con la misma idea.\n\nUn flujo que me sirve:\n\n1. Dibujar primero en una cuadrícula 2:1 (cada carácter es el doble de alto que de ancho).\n2. Exportar la paleta a mano y anotar los códigos de color ANSI.\n3. Un script que convierta la imagen a texto, celda por celda.\n\n> el límite no es la terminal, es tu paciencia\n\nLo bueno: corre en cualquier terminal, hasta por SSH, y pesa nada. Lo malo: si la fuente del sistema no es monoespaciada, se desarma todo.", 98, false},
	{"sprite", "arte", models.KindShort, "",
		"Paleta limitada, mente abierta.", 64, false},
	{"bruma", "arte", models.KindShort, "",
		"Sacar fotos en analógico te obliga a mirar dos veces.", 42, false},
	{"dama", "arte", models.KindShort, "",
		"El collage es paciencia con tijera.", 22, false},
	{"pixel", "arte", models.KindLong, "Dithering: el truco que salvó a los 8 bits",
		"Cuando la paleta no alcanza, se mezcla a mano: puntos alternados que el ojo lee como un color nuevo. Sigue vigente en pantallas chicas.\n\nLos patrones clásicos: tablero de ajedrez para el 50%, líneas para los tonos medios y un patrón más denso para los oscuros. El orden importa: si el patrón se repite demasiado, el ojo lo ve como textura y no como color.\n\nDónde se nota la diferencia: en degradados de cielo, en sombras sobre piel y en el agua. Un degradado con cuatro tonos y buen dithering se ve mejor que uno con dieciséis tonos y bandas.\n\n> el patrón correcto es el que no se ve\n\nEn pantallas de alta densidad casi no hace falta, pero en un panel chico o en una consola portátil vieja sigue siendo la diferencia entre una imagen y una mancha.", 10, false},

	// anime
	{"anime", "anime", models.KindLong, "Maratón de los 90: por dónde empezar",
		"Elegí tres series cortas, una de cada género, y no leas nada antes. La mitad de la gracia era llegar sin spoilers ni rankings.\n\nCómo armé el maratón:\n\n1. Una de ciencia ficción con final cerrado, de 26 episodios o menos.\n2. Una de la vida cotidiana, para descansar entre arcos.\n3. Una de acción, para el final, cuando ya tenés el ritmo.\n\nReglas de la casa: un episodio por noche, sin celular, y el opening completo las primeras veces. Si a la mitad no te engancha, se cambia: no hay premio por terminar algo que no disfrutás.\n\n> y en lo posible, audio original con subtítulos\n\nLo que no haría: empezar por la serie más larga y famosa. Es la receta para abandonar en el episodio doce y culpar al género.", 94, false},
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
		"Menos de doscientas páginas cada uno, de esos que se leen en dos tardes. Volver a leer seguido es más fácil si el libro no te intimida.\n\nLos tres, sin nombres para no spoilear:\n\n1. Una novela corta de un autor que escribe como si tuviera apuro, con capítulos de tres páginas.\n2. Un libro de cuentos donde cada relato es una escena y nada más.\n3. Una crónica de viaje de alguien que no sabe adónde va.\n\nLa regla que me sirvió: veinte minutos por día, siempre a la misma hora, con el libro a la vista y el celular en otra habitación.\n\n> el hábito se arma con libros cortos\n\nEl más corto de los tres tiene noventa páginas. Si arrancás por ese, en una semana ya estás leyendo el segundo.", 86, false},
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
		"Harina, agua, sal y tiempo. El secreto no es la fuerza, es esperar.\n\nLa receta base, en porcentajes para que escale: 100 de harina, 70 de agua, 2 de sal y 20 de masa madre. Mezclar, dejar reposar veinte minutos y recién ahí amasar un poco. No hace falta amasar diez minutos como dicen los videos.\n\nFermentación: cuatro horas a temperatura ambiente y después heladera, de un día para el otro. El frío hace que el sabor se ponga ácido y complejo. Si tenés apuro, dos horas y a horno: sale rico, pero se nota.\n\nHorneado: horno bien caliente con una fuente de agua abajo los primeros quince minutos, y después sin vapor hasta que la corteza cante al golpearla.\n\n> si la masa se pega, no agregues harina: mojate las manos\n\nErrores que cometí: usar levadura comercial de más (sale con sabor a pan de molde), hornear con el horno tibio y cortar el pan caliente. El último es el más difícil de evitar.", 78, true},
	{"hornero", "cocina", models.KindShort, "",
		"El secreto del guiso es no apurarlo.", 56, false},
	{"michi", "cocina", models.KindShort, "",
		"Dejé la masa cerca del gato. Error.", 28, false},
	{"bruma", "cocina", models.KindShort, "",
		"La cocina con buena luz hace que todo salga mejor.", 11, false},
	{"hornero", "cocina", models.KindLong, "Tres desastres y una receta que salió bien",
		"El primero se quemó, al segundo le faltó sal y el tercero quedó crudo en el centro. El cuarto salió bien y no tengo idea de qué hice distinto.\n\nEl primer desastre: horno a temperatura de \"más o menos\" y un molde que no conocía. Salió carbón por fuera y masa por dentro. Lección: termómetro de horno, no confianza.\n\nEl segundo: me olvidé la sal. Un pan sin sal se puede comer, pero no se disfruta. Lección: dejar los ingredientes medidos antes de empezar.\n\nEl tercero: apuro. Lo saqué antes de tiempo porque la corteza se veía dorada, y adentro estaba crudo. Lección: golpear la base y escuchar hueco.\n\nEl cuarto: misma receta que el primero, misma harina, misma levadura. Salió bien. La única diferencia fue el tiempo de fermentación, que ese día no apuré.\n\n> anotá siempre lo que hacés, incluso cuando sale mal\n\nLa receta no es el problema; el problema es cocinar sin medir ni anotar. Ahora tengo un cuaderno con fechas y resultados, y el pan sale igual dos veces seguidas.", 2, false},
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
