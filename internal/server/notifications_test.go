package server_test

import (
	stdhttp "net/http"
	"strings"
	"testing"

	"gorm.io/gorm"

	app "cdc/internal/server"

	"cdc/internal/models"
)

// notificationsFor devuelve los avisos del usuario, del más viejo al más nuevo.
func notificationsFor(t *testing.T, gdb *gorm.DB, userID uint) []models.Notification {
	t.Helper()
	var ns []models.Notification
	if err := gdb.Where("user_id = ?", userID).Order("id ASC").Find(&ns).Error; err != nil {
		t.Fatal(err)
	}
	return ns
}

// loginUser crea la cuenta si no existe y devuelve el cliente logueado con su
// CSRF y el id del usuario.
func loginUser(t *testing.T, s *app.Server, gdb *gorm.DB, username string) (*stdhttp.Client, string, string, uint) {
	t.Helper()
	var u models.User
	if err := gdb.Where("username = ?", username).First(&u).Error; err != nil {
		u = models.User{Username: username, PasswordHash: mustHash(t, "clave12345"), CreatedAt: models.Now()}
		if err := gdb.Create(&u).Error; err != nil {
			t.Fatal(err)
		}
	}
	c, ts := newClient(t, s)
	token := loginAs(t, c, ts, username, "clave12345")
	return c, ts, token, u.ID
}

func TestNotificationOnPostVote(t *testing.T) {
	s, gdb := newTestServer(t)
	_, _, _, autor := loginUser(t, s, gdb, "autor")
	id := seedPost(t, gdb, autor, "short", "", "votable", 1, 0)
	c, ts, token, _ := loginUser(t, s, gdb, "votante")

	if st, _ := hxPost(t, c, ts, "/posts/"+itoa(id)+"/vote?dir=up", token, "vote-"+itoa(id)); st != stdhttp.StatusOK {
		t.Fatalf("voto a favor: status=%d", st)
	}
	ns := notificationsFor(t, gdb, autor)
	if len(ns) != 1 || ns[0].Kind != models.NotifyPostVote {
		t.Fatalf("debería haber 1 aviso de voto, hay %d: %+v", len(ns), ns)
	}

	// El voto en contra no avisa y retira el aviso del voto a favor, que ya no
	// corresponde.
	if st, _ := hxPost(t, c, ts, "/posts/"+itoa(id)+"/vote?dir=down", token, "vote-"+itoa(id)); st != stdhttp.StatusOK {
		t.Fatalf("voto en contra: status=%d", st)
	}
	if got := len(notificationsFor(t, gdb, autor)); got != 0 {
		t.Fatalf("el voto en contra debería retirar el aviso; hay %d avisos", got)
	}
}

// Alternar el voto no duplica el aviso; deshacer el voto a favor lo retira.
func TestNotificationVoteDeduped(t *testing.T) {
	s, gdb := newTestServer(t)
	_, _, _, autor := loginUser(t, s, gdb, "autor")
	id := seedPost(t, gdb, autor, "short", "", "votable", 1, 0)
	c, ts, token, _ := loginUser(t, s, gdb, "votante")
	path := "/posts/" + itoa(id) + "/vote?dir=up"

	if st, _ := hxPost(t, c, ts, path, token, "vote-"+itoa(id)); st != stdhttp.StatusOK {
		t.Fatalf("voto up: status=%d", st)
	}
	if st, _ := hxPost(t, c, ts, "/posts/"+itoa(id)+"/vote?dir=down", token, "vote-"+itoa(id)); st != stdhttp.StatusOK {
		t.Fatalf("voto down: status=%d", st)
	}
	if st, _ := hxPost(t, c, ts, path, token, "vote-"+itoa(id)); st != stdhttp.StatusOK {
		t.Fatalf("voto up repetido: status=%d", st)
	}
	if got := len(notificationsFor(t, gdb, autor)); got != 1 {
		t.Fatalf("alternar el voto no debería duplicar avisos, hay %d", got)
	}

	// Deshacer el voto a favor retira el aviso pendiente.
	if st, _ := hxPost(t, c, ts, path, token, "vote-"+itoa(id)); st != stdhttp.StatusOK {
		t.Fatalf("desvotar: status=%d", st)
	}
	if got := len(notificationsFor(t, gdb, autor)); got != 0 {
		t.Fatalf("deshacer el voto debería retirar el aviso, hay %d", got)
	}
}

// Lo mismo para los votos de comentario.
func TestCommentVoteNotificationDeduped(t *testing.T) {
	s, gdb := newTestServer(t)
	_, _, _, autor := loginUser(t, s, gdb, "autor")
	postID := seedPost(t, gdb, autor, "short", "", "post votable", 1, 0)
	comment := models.Comment{PostID: postID, AuthorID: autor, Content: "comentario", CreatedAt: models.Now()}
	if err := gdb.Create(&comment).Error; err != nil {
		t.Fatal(err)
	}
	c, ts, token, _ := loginUser(t, s, gdb, "votante")
	cvPath := "/comments/" + itoa(comment.ID) + "/vote?dir=up"

	if st, _ := hxPost(t, c, ts, cvPath, token, "cvote-"+itoa(comment.ID)); st != stdhttp.StatusOK {
		t.Fatalf("voto up: status=%d", st)
	}
	if st, _ := hxPost(t, c, ts, "/comments/"+itoa(comment.ID)+"/vote?dir=down", token, "cvote-"+itoa(comment.ID)); st != stdhttp.StatusOK {
		t.Fatalf("voto down: status=%d", st)
	}
	if st, _ := hxPost(t, c, ts, cvPath, token, "cvote-"+itoa(comment.ID)); st != stdhttp.StatusOK {
		t.Fatalf("voto up repetido: status=%d", st)
	}
	ns := notificationsFor(t, gdb, autor)
	if len(ns) != 1 || ns[0].Kind != models.NotifyCommentVote {
		t.Fatalf("debería haber 1 aviso de voto de comentario, hay %d: %+v", len(ns), ns)
	}
	if st, _ := hxPost(t, c, ts, cvPath, token, "cvote-"+itoa(comment.ID)); st != stdhttp.StatusOK {
		t.Fatalf("desvotar: status=%d", st)
	}
	if got := len(notificationsFor(t, gdb, autor)); got != 0 {
		t.Fatalf("deshacer el voto debería retirar el aviso, hay %d", got)
	}
}

func TestNotificationNotSelf(t *testing.T) {
	s, gdb := newTestServer(t)
	cAutor, tsAutor, tokenAutor, autor := loginUser(t, s, gdb, "autor")
	id := seedPost(t, gdb, autor, "short", "", "propio", 1, 0)

	// Otro vota: el aviso va para el autor.
	c, ts, token, _ := loginUser(t, s, gdb, "otro")
	if st, _ := hxPost(t, c, ts, "/posts/"+itoa(id)+"/vote?dir=up", token, "vote-"+itoa(id)); st != stdhttp.StatusOK {
		t.Fatalf("voto de otro: status=%d", st)
	}
	if got := len(notificationsFor(t, gdb, autor)); got != 1 {
		t.Fatalf("debería haber 1 aviso para el autor, hay %d", got)
	}

	// El propio autor votándose no genera aviso.
	if st, _ := hxPost(t, cAutor, tsAutor, "/posts/"+itoa(id)+"/vote?dir=up", tokenAutor, "vote-"+itoa(id)); st != stdhttp.StatusOK {
		t.Fatalf("voto propio: status=%d", st)
	}
	if got := len(notificationsFor(t, gdb, autor)); got != 1 {
		t.Fatalf("votarse a uno mismo no debería avisar; hay %d avisos", got)
	}
}

func TestNotificationOnCommentAndReply(t *testing.T) {
	s, gdb := newTestServer(t)
	_, _, _, autor := loginUser(t, s, gdb, "autor")
	id := seedPost(t, gdb, autor, "long", "post comentado", "contenido", 1, 0)

	c1, ts1, tok1, comentarista := loginUser(t, s, gdb, "comentarista")
	cm := commentOn(t, c1, ts1, tok1, id, 0, "primer comentario")
	if got := len(notificationsFor(t, gdb, autor)); got != 1 {
		t.Fatalf("el autor del post debería tener 1 aviso, tiene %d", got)
	}

	c2, ts2, tok2, _ := loginUser(t, s, gdb, "replicador")
	commentOn(t, c2, ts2, tok2, id, cm, "una respuesta")
	ns := notificationsFor(t, gdb, comentarista)
	if len(ns) != 1 || ns[0].Kind != models.NotifyReply {
		t.Fatalf("el autor del comentario debería tener 1 aviso de respuesta: %+v", ns)
	}
	if got := len(notificationsFor(t, gdb, autor)); got != 2 {
		t.Fatalf("el autor del post debería tener 2 avisos (comentario y respuesta), tiene %d", got)
	}
}

func TestNotificationOnFollow(t *testing.T) {
	s, gdb := newTestServer(t)
	_, _, _, autor := loginUser(t, s, gdb, "autor")
	c, ts, token, _ := loginUser(t, s, gdb, "seguidor")

	if st, _ := hxPost(t, c, ts, "/u/autor/follow", token, "follow-autor"); st != stdhttp.StatusOK {
		t.Fatalf("seguir: status=%d", st)
	}
	ns := notificationsFor(t, gdb, autor)
	if len(ns) != 1 || ns[0].Kind != models.NotifyFollow {
		t.Fatalf("debería haber 1 aviso de follow: %+v", ns)
	}
	// Dejar de seguir no avisa de nuevo.
	if st, _ := hxPost(t, c, ts, "/u/autor/follow", token, "follow-autor"); st != stdhttp.StatusOK {
		t.Fatalf("dejar de seguir: status=%d", st)
	}
	if got := len(notificationsFor(t, gdb, autor)); got != 1 {
		t.Fatalf("dejar de seguir no debería avisar; hay %d avisos", got)
	}
}

func TestNotificationsPageBadgeAndRead(t *testing.T) {
	s, gdb := newTestServer(t)
	_, _, _, autor := loginUser(t, s, gdb, "autor")
	id := seedPost(t, gdb, autor, "long", "post votado", "contenido", 1, 0)
	cVot, tsVot, token, _ := loginUser(t, s, gdb, "votante")
	if st, _ := hxPost(t, cVot, tsVot, "/posts/"+itoa(id)+"/vote?dir=up", token, "vote-"+itoa(id)); st != stdhttp.StatusOK {
		t.Fatalf("voto: status=%d", st)
	}

	c, ts, _, _ := loginUser(t, s, gdb, "autor")
	home := getBody(t, c, ts+"/")
	if !strings.Contains(home, "notificaciones <b>1</b>") {
		t.Fatalf("el header debería mostrar el badge de no leídas; body: %.400s", home)
	}

	page := getBody(t, c, ts+"/notificaciones")
	for _, want := range []string{"votó tu post", "@votante", "post votado", `href="/posts/` + itoa(id) + `"`} {
		if !strings.Contains(page, want) {
			t.Errorf("la página debería mostrar %q", want)
		}
	}

	after := getBody(t, c, ts+"/")
	if strings.Contains(after, "notificaciones <b>") {
		t.Fatal("al abrir la página los avisos deberían quedar leídos")
	}
}

// Un aviso con destino irresoluble (post borrado) se muestra igual: si se
// salteara, el listado tendría menos ítems que el total del pager.
func TestNotificationWithoutTargetStillShows(t *testing.T) {
	s, gdb := newTestServer(t)
	_, _, _, autor := loginUser(t, s, gdb, "autor")
	_, _, _, actor := loginUser(t, s, gdb, "actor")
	missing := uint(9999)
	if err := gdb.Create(&models.Notification{
		UserID: autor, ActorID: actor, Kind: models.NotifyPostVote,
		PostID: &missing, CreatedAt: models.Now(),
	}).Error; err != nil {
		t.Fatal(err)
	}

	c, ts, _, _ := loginUser(t, s, gdb, "autor")
	page := getBody(t, c, ts+"/notificaciones")
	if !strings.Contains(page, "votó tu post") || !strings.Contains(page, "@actor") {
		t.Fatalf("el aviso sin destino debería mostrarse igual; body: %.400s", page)
	}
}

func TestNotificationsRequireLogin(t *testing.T) {
	s, _ := newTestServer(t)
	c, ts := newClient(t, s)
	res, err := c.Get(ts + "/notificaciones")
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusSeeOther || res.Header.Get("Location") != "/login?next=%2Fnotificaciones" {
		t.Fatalf("anónimo debería ir a /login con next, status=%d loc=%q", res.StatusCode, res.Header.Get("Location"))
	}
}
