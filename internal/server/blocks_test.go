package server_test

import (
	stdhttp "net/http"
	"net/url"
	"strings"
	"testing"

	"cdc/internal/models"
)

func TestBlockHidesContentBothWays(t *testing.T) {
	s, gdb := newTestServer(t)
	autora, ts := newClient(t, s)
	vecino, _ := newClient(t, s)
	au := models.User{Username: "autora", PasswordHash: mustHash(t, "clave12345"), CreatedAt: models.Now()}
	ve := models.User{Username: "vecino", PasswordHash: mustHash(t, "clave12345"), CreatedAt: models.Now()}
	if err := gdb.Create(&au).Error; err != nil {
		t.Fatal(err)
	}
	if err := gdb.Create(&ve).Error; err != nil {
		t.Fatal(err)
	}
	tokenA := loginAs(t, autora, ts, "autora", "clave12345")
	loginAs(t, vecino, ts, "vecino", "clave12345")
	seedPost(t, gdb, au.ID, "short", "", "texto de la autora", 1, 1)
	seedPost(t, gdb, ve.ID, "short", "", "texto del vecino", 1, 5)

	if res, err := autora.PostForm(ts+"/u/vecino/block", url.Values{"csrf": {tokenA}}); err != nil {
		t.Fatal(err)
	} else {
		res.Body.Close()
	}

	html := getBody(t, autora, ts+"/")
	if strings.Contains(html, "texto del vecino") || strings.Contains(html, "@vecino") {
		t.Fatal("la autora no debería ver contenido ni menciones del vecino")
	}
	if !strings.Contains(html, "texto de la autora") {
		t.Fatal("la autora debería seguir viendo su propio contenido")
	}

	html = getBody(t, vecino, ts+"/")
	if strings.Contains(html, "texto de la autora") || strings.Contains(html, "@autora") {
		t.Fatal("el vecino no debería ver contenido ni menciones de la autora")
	}
	if !strings.Contains(html, "texto del vecino") {
		t.Fatal("el vecino debería seguir viendo su propio contenido")
	}

	// La búsqueda también respeta el bloqueo.
	html = getBody(t, autora, ts+"/buscar?q=texto")
	if strings.Contains(html, "texto del vecino") {
		t.Fatal("la búsqueda no debería devolver posts de bloqueados")
	}
	// Ni los usuarios bloqueados aparecen en resultados ni sugerencias.
	html = getBody(t, autora, ts+"/buscar?q=vecino")
	if strings.Contains(html, `href="/u/vecino"`) {
		t.Fatal("la búsqueda no debería listar usuarios bloqueados")
	}
	html = getBody(t, autora, ts+"/buscar/sugerencias?q=vecino")
	if strings.Contains(html, `href="/u/vecino"`) {
		t.Fatal("las sugerencias no deberían listar usuarios bloqueados")
	}

	// Un tercero sigue viendo todo.
	neutral, _ := newClient(t, s)
	html = getBody(t, neutral, ts+"/")
	if !strings.Contains(html, "texto del vecino") || !strings.Contains(html, "texto de la autora") {
		t.Fatal("sin bloqueo de por medio, el feed debería mostrar ambos posts")
	}
}

func TestBlockHidesProfilesAndPosts(t *testing.T) {
	s, gdb := newTestServer(t)
	autora, ts := newClient(t, s)
	vecino, _ := newClient(t, s)
	au := models.User{Username: "autora", PasswordHash: mustHash(t, "clave12345"), CreatedAt: models.Now()}
	ve := models.User{Username: "vecino", PasswordHash: mustHash(t, "clave12345"), CreatedAt: models.Now()}
	if err := gdb.Create(&au).Error; err != nil {
		t.Fatal(err)
	}
	if err := gdb.Create(&ve).Error; err != nil {
		t.Fatal(err)
	}
	pAutora := seedPost(t, gdb, au.ID, "short", "", "post de la autora", 1, 0)
	pVecino := seedPost(t, gdb, ve.ID, "short", "", "post del vecino", 1, 0)
	token := loginAs(t, autora, ts, "autora", "clave12345")
	loginAs(t, vecino, ts, "vecino", "clave12345")
	if res, err := autora.PostForm(ts+"/u/vecino/block", url.Values{"csrf": {token}}); err != nil {
		t.Fatal(err)
	} else {
		res.Body.Close()
	}

	for _, path := range []string{"/u/vecino", postPath(pVecino)} {
		res, err := autora.Get(ts + path)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != stdhttp.StatusNotFound {
			t.Fatalf("%s de un bloqueado debería dar 404, status=%d", path, res.StatusCode)
		}
	}
	for _, path := range []string{"/u/autora", postPath(pAutora)} {
		res, err := autora.Get(ts + path)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != stdhttp.StatusOK {
			t.Fatalf("%s propio debería dar 200, status=%d", path, res.StatusCode)
		}
	}
	// Del otro lado también: el bloqueado no ve el perfil ni el post de la autora.
	for _, path := range []string{"/u/autora", postPath(pAutora)} {
		res, err := vecino.Get(ts + path)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != stdhttp.StatusNotFound {
			t.Fatalf("del lado bloqueado, %s debería dar 404, status=%d", path, res.StatusCode)
		}
	}
}

func TestBlockPreventsInteractions(t *testing.T) {
	s, gdb := newTestServer(t)
	autora, ts := newClient(t, s)
	vecino, _ := newClient(t, s)
	au := models.User{Username: "autora", PasswordHash: mustHash(t, "clave12345"), CreatedAt: models.Now()}
	ve := models.User{Username: "vecino", PasswordHash: mustHash(t, "clave12345"), CreatedAt: models.Now()}
	if err := gdb.Create(&au).Error; err != nil {
		t.Fatal(err)
	}
	if err := gdb.Create(&ve).Error; err != nil {
		t.Fatal(err)
	}
	pid := seedPost(t, gdb, au.ID, "short", "", "un post", 1, 0)
	tokenA := loginAs(t, autora, ts, "autora", "clave12345")
	tokenB := loginAs(t, vecino, ts, "vecino", "clave12345")

	if res, err := autora.PostForm(ts+"/u/vecino/block", url.Values{"csrf": {tokenA}}); err != nil {
		t.Fatal(err)
	} else {
		res.Body.Close()
	}

	checks := []struct {
		name string
		path string
		want int
	}{
		{"seguir", "/u/autora/follow", stdhttp.StatusForbidden},
		{"mensaje", "/mensajes/autora", stdhttp.StatusForbidden},
		{"comentar", postPath(pid) + "/comments", stdhttp.StatusNotFound},
		{"votar", postPath(pid) + "/vote?dir=up", stdhttp.StatusNotFound},
		{"guardar", postPath(pid) + "/save", stdhttp.StatusNotFound},
		{"ocultar", postPath(pid) + "/hide", stdhttp.StatusNotFound},
	}
	for _, c := range checks {
		values := url.Values{"csrf": {tokenB}, "body": {"hola"}, "content": {"hola"}}
		res, err := vecino.PostForm(ts+c.path, values)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != c.want {
			t.Fatalf("%s bloqueado: status=%d, se esperaba %d", c.name, res.StatusCode, c.want)
		}
	}

	html := getBody(t, vecino, ts+"/mensajes/autora")
	if !strings.Contains(html, "no acepta mensajes privados") || strings.Contains(html, `name="body"`) {
		t.Fatal("la conversación bloqueada debería explicar el motivo sin composer")
	}
}

func TestBlockDeletesFollowsAndNotifications(t *testing.T) {
	s, gdb := newTestServer(t)
	autora, ts := newClient(t, s)
	vecino, _ := newClient(t, s)
	au := models.User{Username: "autora", PasswordHash: mustHash(t, "clave12345"), CreatedAt: models.Now()}
	ve := models.User{Username: "vecino", PasswordHash: mustHash(t, "clave12345"), CreatedAt: models.Now()}
	if err := gdb.Create(&au).Error; err != nil {
		t.Fatal(err)
	}
	if err := gdb.Create(&ve).Error; err != nil {
		t.Fatal(err)
	}
	pid := seedPost(t, gdb, au.ID, "short", "", "un post", 1, 0)
	tokenA := loginAs(t, autora, ts, "autora", "clave12345")
	tokenB := loginAs(t, vecino, ts, "vecino", "clave12345")

	if res, err := vecino.PostForm(ts+"/u/autora/follow", url.Values{"csrf": {tokenB}}); err != nil {
		t.Fatal(err)
	} else {
		res.Body.Close()
	}
	if res, err := vecino.PostForm(ts+postPath(pid)+"/vote?dir=up", url.Values{"csrf": {tokenB}}); err != nil {
		t.Fatal(err)
	} else {
		res.Body.Close()
	}
	var notes int64
	gdb.Model(&models.Notification{}).Count(&notes)
	if notes == 0 {
		t.Fatal("el follow y el voto deberían haber generado avisos")
	}

	if res, err := autora.PostForm(ts+"/u/vecino/block", url.Values{"csrf": {tokenA}}); err != nil {
		t.Fatal(err)
	} else {
		res.Body.Close()
	}

	var follows int64
	gdb.Model(&models.Follow{}).
		Where("(follower_id = ? AND followee_id = ?) OR (follower_id = ? AND followee_id = ?)",
			au.ID, ve.ID, ve.ID, au.ID).
		Count(&follows)
	if follows != 0 {
		t.Fatalf("el bloqueo debería cortar los follows, quedan %d", follows)
	}
	gdb.Model(&models.Notification{}).Count(&notes)
	if notes != 0 {
		t.Fatalf("el bloqueo debería borrar los avisos entre ambos, quedan %d", notes)
	}
}

func TestBlockToggleFromSettings(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	au := models.User{Username: "autora", PasswordHash: mustHash(t, "clave12345"), CreatedAt: models.Now()}
	ve := models.User{Username: "vecino", PasswordHash: mustHash(t, "clave12345"), CreatedAt: models.Now()}
	if err := gdb.Create(&au).Error; err != nil {
		t.Fatal(err)
	}
	if err := gdb.Create(&ve).Error; err != nil {
		t.Fatal(err)
	}
	token := loginAs(t, c, ts, "autora", "clave12345")

	res, err := c.PostForm(ts+"/u/vecino/block", url.Values{"csrf": {token}})
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusSeeOther {
		t.Fatalf("bloquear sin htmx debería redirigir, status=%d", res.StatusCode)
	}
	html := getBody(t, c, ts+"/settings?tab=privacidad")
	if !strings.Contains(html, "@vecino") || !strings.Contains(html, "desbloquear") {
		t.Fatal("la lista de bloqueados debería mostrar al vecino con desbloquear")
	}

	// Desbloquear desde el formulario de la lista.
	res, err = c.PostForm(ts+"/u/vecino/block", url.Values{"csrf": {token}})
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	html = getBody(t, c, ts+"/settings?tab=privacidad")
	if strings.Contains(html, "desbloquear") || !strings.Contains(html, "no bloqueaste a nadie") {
		t.Fatal("tras desbloquear la lista debería quedar vacía")
	}
}

func TestBlockHidesComments(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	au := models.User{Username: "autora", PasswordHash: mustHash(t, "clave12345"), CreatedAt: models.Now()}
	ve := models.User{Username: "vecino", PasswordHash: mustHash(t, "clave12345"), CreatedAt: models.Now()}
	neu := models.User{Username: "neutral", PasswordHash: mustHash(t, "clave12345"), CreatedAt: models.Now()}
	for _, u := range []*models.User{&au, &ve, &neu} {
		if err := gdb.Create(u).Error; err != nil {
			t.Fatal(err)
		}
	}
	pid := seedPost(t, gdb, neu.ID, "short", "", "post neutral", 1, 0)
	if err := gdb.Create(&models.Comment{
		PostID: pid, AuthorID: ve.ID, Content: "comentario del vecino", CreatedAt: models.Now(),
	}).Error; err != nil {
		t.Fatal(err)
	}
	token := loginAs(t, c, ts, "autora", "clave12345")
	if res, err := c.PostForm(ts+"/u/vecino/block", url.Values{"csrf": {token}}); err != nil {
		t.Fatal(err)
	} else {
		res.Body.Close()
	}

	html := getBody(t, c, ts+postPath(pid))
	if strings.Contains(html, "comentario del vecino") {
		t.Fatal("el comentario del bloqueado no debería verse")
	}

	neutral, _ := newClient(t, s)
	html = getBody(t, neutral, ts+postPath(pid))
	if !strings.Contains(html, "comentario del vecino") {
		t.Fatal("un tercero debería seguir viendo el comentario")
	}
}

func TestBlockHidesCommunityPreviewsAndProfileContext(t *testing.T) {
	s, gdb := newTestServer(t)
	client, ts, _, viewer := loginUser(t, s, gdb, "lectora")
	blocked := seedUser(t, gdb, "bloqueado")
	neutral := seedUser(t, gdb, "neutral")
	community := seedCommunity(t, gdb, "pruebas", "pruebas", "descripción")
	visible := seedPost(t, gdb, neutral, "short", "", "post visible", 1, 0)
	hidden := seedPost(t, gdb, blocked, "short", "", "contexto bloqueado", 1, 99)
	if err := gdb.Model(&models.Post{}).Where("id IN ?", []uint{visible, hidden}).
		Update("community_id", community.ID).Error; err != nil {
		t.Fatal(err)
	}
	comments := []models.Comment{
		{PostID: visible, AuthorID: neutral, Content: "comentario visible", CreatedAt: 1},
		{PostID: visible, AuthorID: blocked, Content: "comentario oculto uno", CreatedAt: 2},
		{PostID: visible, AuthorID: blocked, Content: "comentario oculto dos", CreatedAt: 3},
		{PostID: visible, AuthorID: blocked, Content: "comentario oculto tres", CreatedAt: 4},
		{PostID: hidden, AuthorID: neutral, Content: "respuesta en post bloqueado", CreatedAt: 5},
	}
	if err := gdb.Create(&comments).Error; err != nil {
		t.Fatal(err)
	}
	if err := gdb.Create(&models.Block{BlockerID: blocked, BlockedID: viewer, CreatedAt: models.Now()}).Error; err != nil {
		t.Fatal(err)
	}

	html := getBody(t, client, ts+"/c/pruebas")
	if !strings.Contains(html, "comentario visible") || strings.Contains(html, "comentario oculto") || strings.Contains(html, "/u/bloqueado") {
		t.Fatal("la comunidad debería filtrar vistas previas antes del tope y ocultar al contribuyente bloqueado")
	}
	for _, tab := range []string{"overview", "comments"} {
		html := getBody(t, client, ts+"/u/neutral?tab="+tab)
		if !strings.Contains(html, "comentario visible") || strings.Contains(html, "contexto bloqueado") ||
			strings.Contains(html, "respuesta en post bloqueado") {
			t.Errorf("la pestaña %s debería filtrar comentarios en posts de cuentas bloqueadas", tab)
		}
	}
}
