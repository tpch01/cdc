package server_test

import (
	stdhttp "net/http"
	"net/url"
	"strings"
	"testing"

	"cdc/internal/models"
)

// Las secciones de avisos y privacidad solo aparecen con sesión.
func TestUserPrefsSections(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	u := models.User{Username: "temero", PasswordHash: mustHash(t, "clave12345"), CreatedAt: models.Now()}
	if err := gdb.Create(&u).Error; err != nil {
		t.Fatal(err)
	}

	html := getBody(t, c, ts+"/settings")
	if strings.Contains(html, "guardar avisos") || strings.Contains(html, "guardar privacidad") {
		t.Fatal("un anónimo no debería ver avisos ni privacidad")
	}

	loginAs(t, c, ts, "temero", "clave12345")
	html = getBody(t, c, ts+"/settings")
	for _, tab := range []string{"cuenta", "avisos", "privacidad"} {
		if !strings.Contains(html, ">"+tab+"<") {
			t.Fatalf("con sesión /settings debería listar la tab %q", tab)
		}
	}
	html = getBody(t, c, ts+"/settings?tab=avisos")
	if !strings.Contains(html, "guardar avisos") {
		t.Fatal("la tab de avisos debería traer el formulario de notificaciones")
	}
	html = getBody(t, c, ts+"/settings?tab=privacidad")
	for _, want := range []string{"guardar privacidad", "solo a quienes sigo", "no indexar mi perfil", "no aparecer como online", "bloqueados"} {
		if !strings.Contains(html, want) {
			t.Fatalf("la tab de privacidad debería mostrar %q", want)
		}
	}
}

func TestUserPrefsSilencesNotificationType(t *testing.T) {
	s, gdb := newTestServer(t)
	a, ts := newClient(t, s)
	b, _ := newClient(t, s)
	autora := models.User{Username: "autora", PasswordHash: mustHash(t, "clave12345"), CreatedAt: models.Now()}
	votante := models.User{Username: "votante", PasswordHash: mustHash(t, "clave12345"), CreatedAt: models.Now()}
	if err := gdb.Create(&autora).Error; err != nil {
		t.Fatal(err)
	}
	if err := gdb.Create(&votante).Error; err != nil {
		t.Fatal(err)
	}
	tokenA := loginAs(t, a, ts, "autora", "clave12345")
	tokenB := loginAs(t, b, ts, "votante", "clave12345")
	p1 := seedPost(t, gdb, autora.ID, "short", "", "post uno", 1, 0)
	p2 := seedPost(t, gdb, autora.ID, "short", "", "post dos", 1, 0)

	if res, err := b.PostForm(ts+postPath(p1)+"/vote?dir=up", url.Values{"csrf": {tokenB}}); err != nil {
		t.Fatal(err)
	} else {
		res.Body.Close()
	}

	// La autora silencia solo los votos a posts: el resto sigue activado.
	res, err := a.PostForm(ts+"/settings/avisos", url.Values{
		"notify_comment_vote": {"si"},
		"notify_comment":      {"si"},
		"notify_reply":        {"si"},
		"notify_follow":       {"si"},
		"csrf":                {tokenA},
	})
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusSeeOther {
		t.Fatalf("guardar avisos: status=%d", res.StatusCode)
	}
	var prefs models.UserPrefs
	if err := gdb.First(&prefs, autora.ID).Error; err != nil {
		t.Fatal(err)
	}
	if prefs.NotifyPostVote || !prefs.NotifyFollow {
		t.Fatalf("preferencias inesperadas: %+v", prefs)
	}

	if res, err := b.PostForm(ts+postPath(p2)+"/vote?dir=up", url.Values{"csrf": {tokenB}}); err != nil {
		t.Fatal(err)
	} else {
		res.Body.Close()
	}

	var notes int64
	gdb.Model(&models.Notification{}).Where("user_id = ?", autora.ID).Count(&notes)
	if notes != 1 {
		t.Fatalf("debería quedar un solo aviso (el previo al silencio), hay %d", notes)
	}
}

func TestUserPrefsMessagePolicy(t *testing.T) {
	s, gdb := newTestServer(t)
	a, ts := newClient(t, s)
	b, _ := newClient(t, s)
	autora := models.User{Username: "autora", PasswordHash: mustHash(t, "clave12345"), CreatedAt: models.Now()}
	vecino := models.User{Username: "vecino", PasswordHash: mustHash(t, "clave12345"), CreatedAt: models.Now()}
	if err := gdb.Create(&autora).Error; err != nil {
		t.Fatal(err)
	}
	if err := gdb.Create(&vecino).Error; err != nil {
		t.Fatal(err)
	}
	tokenA := loginAs(t, a, ts, "autora", "clave12345")
	tokenB := loginAs(t, b, ts, "vecino", "clave12345")

	send := func() *stdhttp.Response {
		t.Helper()
		res, err := b.PostForm(ts+"/mensajes/autora", url.Values{"body": {"hola"}, "csrf": {tokenB}})
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		return res
	}
	privacy := func(values url.Values) {
		t.Helper()
		values.Set("csrf", tokenA)
		res, err := a.PostForm(ts+"/settings/privacidad", values)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != stdhttp.StatusSeeOther {
			t.Fatalf("guardar privacidad: status=%d", res.StatusCode)
		}
	}

	privacy(url.Values{"who_can_message": {"nadie"}})
	if res := send(); res.StatusCode != stdhttp.StatusForbidden {
		t.Fatalf("con nadie el mensaje debería dar 403, status=%d", res.StatusCode)
	}
	html := getBody(t, b, ts+"/mensajes/autora")
	if !strings.Contains(html, "no acepta mensajes privados") || strings.Contains(html, `name="body"`) {
		t.Fatal("la conversación debería avisar y no mostrar el composer")
	}

	privacy(url.Values{"who_can_message": {"seguidos"}})
	if res := send(); res.StatusCode != stdhttp.StatusForbidden {
		t.Fatalf("con seguidos y sin seguimiento debería dar 403, status=%d", res.StatusCode)
	}

	// Que el vecino siga a la autora no alcanza: la política mira a quién sigue ella.
	if res, err := b.PostForm(ts+"/u/autora/follow", url.Values{"csrf": {tokenB}}); err != nil {
		t.Fatal(err)
	} else {
		res.Body.Close()
	}
	if res := send(); res.StatusCode != stdhttp.StatusForbidden {
		t.Fatalf("seguir a la autora no habilita el mensaje, status=%d", res.StatusCode)
	}

	// La autora sigue al vecino: ahora sí.
	if res, err := a.PostForm(ts+"/u/vecino/follow", url.Values{"csrf": {tokenA}}); err != nil {
		t.Fatal(err)
	} else {
		res.Body.Close()
	}
	if res := send(); res.StatusCode != stdhttp.StatusSeeOther {
		t.Fatalf("con seguimiento el mensaje debería enviarse, status=%d", res.StatusCode)
	}
	var messages int64
	gdb.Model(&models.Message{}).Where("from_id = ? AND to_id = ?", vecino.ID, autora.ID).Count(&messages)
	if messages != 1 {
		t.Fatalf("debería haberse guardado un mensaje, hay %d", messages)
	}
}

func TestUserPrefsProfileNoindex(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	autora := models.User{Username: "autora", PasswordHash: mustHash(t, "clave12345"), CreatedAt: models.Now()}
	vecino := models.User{Username: "vecino", PasswordHash: mustHash(t, "clave12345"), CreatedAt: models.Now()}
	if err := gdb.Create(&autora).Error; err != nil {
		t.Fatal(err)
	}
	if err := gdb.Create(&vecino).Error; err != nil {
		t.Fatal(err)
	}
	token := loginAs(t, c, ts, "autora", "clave12345")

	if res, err := c.PostForm(ts+"/settings/privacidad", url.Values{
		"who_can_message": {"todos"},
		"profile_noindex": {"si"},
		"csrf":            {token},
	}); err != nil {
		t.Fatal(err)
	} else {
		res.Body.Close()
	}

	sitemap := getBody(t, c, ts+"/sitemap.xml")
	if strings.Contains(sitemap, "/u/autora") {
		t.Fatal("el perfil con noindex no debería estar en el sitemap")
	}
	if !strings.Contains(sitemap, "/u/vecino") {
		t.Fatal("el resto de los perfiles debería seguir en el sitemap")
	}
	html := getBody(t, c, ts+"/u/autora")
	if !strings.Contains(html, `<meta name="robots" content="noindex">`) {
		t.Fatal("el perfil con noindex debería pedir no ser indexado")
	}
	html = getBody(t, c, ts+"/u/vecino")
	if strings.Contains(html, `content="noindex"`) {
		t.Fatal("un perfil normal no debería llevar noindex")
	}
}

func TestUserPrefsHideOnline(t *testing.T) {
	s, gdb := newTestServer(t)
	if err := gdb.Create(&models.User{
		Username: "autora", PasswordHash: mustHash(t, "clave12345"), LastSeen: models.Now(), CreatedAt: models.Now(),
	}).Error; err != nil {
		t.Fatal(err)
	}
	if err := gdb.Create(&models.User{
		Username: "vecino", PasswordHash: mustHash(t, "clave12345"), LastSeen: models.Now(), CreatedAt: models.Now(),
	}).Error; err != nil {
		t.Fatal(err)
	}
	c, ts := newClient(t, s)
	token := loginAs(t, c, ts, "autora", "clave12345")

	anon, _ := newClient(t, s)
	html := getBody(t, anon, ts+"/")
	if !strings.Contains(html, "<span>online</span><span>2</span>") {
		t.Fatal("sin la preferencia deberían contarse las dos personas online")
	}

	if res, err := c.PostForm(ts+"/settings/privacidad", url.Values{
		"who_can_message": {"todos"},
		"hide_online":     {"si"},
		"csrf":            {token},
	}); err != nil {
		t.Fatal(err)
	} else {
		res.Body.Close()
	}

	html = getBody(t, anon, ts+"/")
	if !strings.Contains(html, "<span>online</span><span>1</span>") {
		t.Fatal("con hide_online la autora no debería contarse como online")
	}
}

func TestUserPrefsUpsertKeepsOtherSections(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	u := models.User{Username: "temero", PasswordHash: mustHash(t, "clave12345"), CreatedAt: models.Now()}
	if err := gdb.Create(&u).Error; err != nil {
		t.Fatal(err)
	}
	token := loginAs(t, c, ts, "temero", "clave12345")

	if res, err := c.PostForm(ts+"/settings/avisos", url.Values{
		"notify_follow": {"si"},
		"csrf":          {token},
	}); err != nil {
		t.Fatal(err)
	} else {
		res.Body.Close()
	}
	if res, err := c.PostForm(ts+"/settings/privacidad", url.Values{
		"who_can_message": {"nadie"},
		"hide_online":     {"si"},
		"csrf":            {token},
	}); err != nil {
		t.Fatal(err)
	} else {
		res.Body.Close()
	}

	var rows []models.UserPrefs
	if err := gdb.Where("user_id = ?", u.ID).Find(&rows).Error; err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 {
		t.Fatalf("debería haber una sola fila de preferencias, hay %d", len(rows))
	}
	got := rows[0]
	if got.NotifyPostVote || got.NotifyCommentVote || got.NotifyComment || got.NotifyReply || !got.NotifyFollow {
		t.Fatalf("los avisos guardados deberían conservarse: %+v", got)
	}
	if got.WhoCanMessage != models.MsgNadie || !got.HideOnline || got.ProfileNoindex {
		t.Fatalf("la privacidad debería conservarse: %+v", got)
	}
}
