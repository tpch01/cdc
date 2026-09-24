package server_test

import (
	"encoding/json"
	"io"
	stdhttp "net/http"
	"net/url"
	"strings"
	"testing"

	"cdc/internal/models"
)

// Las secciones de cuenta solo aparecen con sesión.
func TestSettingsAccountSectionsAnonymous(t *testing.T) {
	s, _ := newTestServer(t)
	c, ts := newClient(t, s)
	html := getBody(t, c, ts+"/settings")
	if strings.Contains(html, "cambiar contraseña") || strings.Contains(html, "borrar mi cuenta") || strings.Contains(html, "guardar avisos") {
		t.Fatal("un anónimo no debería ver las secciones de cuenta")
	}
	for _, tab := range []string{"apariencia", "lectura"} {
		if !strings.Contains(html, `tab=`) || !strings.Contains(html, ">"+tab+"<") {
			t.Fatalf("un anónimo debería ver la tab %q", tab)
		}
	}
	html = getBody(t, c, ts+"/settings?tab=lectura")
	if !strings.Contains(html, "posts por página") {
		t.Fatal("un anónimo debería ver las preferencias de lectura")
	}
	// Las tabs de cuenta piden sesión.
	res, err := c.Get(ts + "/settings?tab=cuenta")
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusSeeOther ||
		res.Header.Get("Location") != "/login?next=%2Fsettings%3Ftab%3Dcuenta" {
		t.Fatalf("?tab=cuenta sin sesión debería ir al login con next, status=%d loc=%q", res.StatusCode, res.Header.Get("Location"))
	}
}

func TestSettingsBioSave(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	u := models.User{Username: "temero", PasswordHash: mustHash(t, "clave12345"), CreatedAt: models.Now()}
	if err := gdb.Create(&u).Error; err != nil {
		t.Fatal(err)
	}
	token := loginAs(t, c, ts, "temero", "clave12345")

	res, err := c.PostForm(ts+"/settings/perfil", url.Values{
		"bio":  {"  me gustan los foros  "},
		"csrf": {token},
	})
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusSeeOther {
		t.Fatalf("guardar bio: status=%d", res.StatusCode)
	}
	var got models.User
	if err := gdb.First(&got, u.ID).Error; err != nil {
		t.Fatal(err)
	}
	if got.Bio != "me gustan los foros" {
		t.Fatalf("la bio debería guardarse sin espacios, es %q", got.Bio)
	}

	html := getBody(t, c, ts+"/u/temero")
	if !strings.Contains(html, "me gustan los foros") {
		t.Fatal("la bio debería verse en el perfil")
	}
}

func TestSettingsBioTooLong(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	u := models.User{Username: "temero", PasswordHash: mustHash(t, "clave12345"), Bio: "vieja", CreatedAt: models.Now()}
	if err := gdb.Create(&u).Error; err != nil {
		t.Fatal(err)
	}
	token := loginAs(t, c, ts, "temero", "clave12345")

	res, err := c.PostForm(ts+"/settings/perfil", url.Values{
		"bio":  {strings.Repeat("a", 201)},
		"csrf": {token},
	})
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusUnprocessableEntity {
		t.Fatalf("bio larga: status=%d", res.StatusCode)
	}
	if !strings.Contains(string(body), "200 caracteres") {
		t.Fatal("debería explicar el límite de la bio")
	}
	var got models.User
	if err := gdb.First(&got, u.ID).Error; err != nil {
		t.Fatal(err)
	}
	if got.Bio != "vieja" {
		t.Fatalf("la bio inválida no debería guardarse, es %q", got.Bio)
	}
}

func TestSettingsPasswordChange(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	u := models.User{Username: "temero", PasswordHash: mustHash(t, "clave12345"), CreatedAt: models.Now()}
	if err := gdb.Create(&u).Error; err != nil {
		t.Fatal(err)
	}
	token := loginAs(t, c, ts, "temero", "clave12345")

	res, err := c.PostForm(ts+"/settings/password", url.Values{
		"actual":  {"clave12345"},
		"nueva":   {"nuevaClave123"},
		"repetir": {"nuevaClave123"},
		"csrf":    {token},
	})
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusSeeOther {
		t.Fatalf("cambiar contraseña: status=%d", res.StatusCode)
	}
	var got models.User
	if err := gdb.First(&got, u.ID).Error; err != nil {
		t.Fatal(err)
	}
	if got.SessionVersion != u.SessionVersion+1 {
		t.Fatalf("la versión de sesión debería subir, es %d", got.SessionVersion)
	}

	// La sesión actual sigue viva; la vieja contraseña ya no entra.
	if res, err = c.PostForm(ts+"/logout", url.Values{"csrf": {token}}); err != nil {
		t.Fatal(err)
	} else {
		res.Body.Close()
	}
	res = postLogin(t, c, ts, "temero", "clave12345")
	if res.StatusCode != stdhttp.StatusUnprocessableEntity {
		t.Fatalf("la contraseña vieja no debería entrar, status=%d", res.StatusCode)
	}
	token = loginAs(t, c, ts, "temero", "nuevaClave123")

	// Un segundo cambio vuelve a subir la versión: el UPDATE es atómico y no
	// reescribe el valor leído al inicio del request.
	res, err = c.PostForm(ts+"/settings/password", url.Values{
		"actual":  {"nuevaClave123"},
		"nueva":   {"otraClave456"},
		"repetir": {"otraClave456"},
		"csrf":    {token},
	})
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusSeeOther {
		t.Fatalf("segundo cambio de contraseña: status=%d", res.StatusCode)
	}
	if err := gdb.First(&got, u.ID).Error; err != nil {
		t.Fatal(err)
	}
	if got.SessionVersion != u.SessionVersion+2 {
		t.Fatalf("la versión debería subir dos veces, es %d", got.SessionVersion)
	}
}

func TestSettingsPasswordChangeClosesOtherSessions(t *testing.T) {
	s, gdb := newTestServer(t)
	a, ts := newClient(t, s)
	b, _ := newClient(t, s)
	u := models.User{Username: "temero", PasswordHash: mustHash(t, "clave12345"), CreatedAt: models.Now()}
	if err := gdb.Create(&u).Error; err != nil {
		t.Fatal(err)
	}
	token := loginAs(t, a, ts, "temero", "clave12345")
	loginAs(t, b, ts, "temero", "clave12345")

	if res, err := a.PostForm(ts+"/settings/password", url.Values{
		"actual":  {"clave12345"},
		"nueva":   {"otraClave123"},
		"repetir": {"otraClave123"},
		"csrf":    {token},
	}); err != nil {
		t.Fatal(err)
	} else {
		res.Body.Close()
		if res.StatusCode != stdhttp.StatusSeeOther {
			t.Fatalf("cambiar contraseña: status=%d", res.StatusCode)
		}
	}

	html := getBody(t, b, ts+"/")
	if strings.Contains(html, "mi perfil") {
		t.Fatal("la otra sesión debería haber quedado cerrada")
	}
	if !strings.Contains(html, "únete a cdc") {
		t.Fatal("la sesión invalidada debería verse como anónima")
	}
}

func TestSettingsSessionsClose(t *testing.T) {
	s, gdb := newTestServer(t)
	a, ts := newClient(t, s)
	b, _ := newClient(t, s)
	u := models.User{Username: "temero", PasswordHash: mustHash(t, "clave12345"), CreatedAt: models.Now()}
	if err := gdb.Create(&u).Error; err != nil {
		t.Fatal(err)
	}
	token := loginAs(t, a, ts, "temero", "clave12345")
	loginAs(t, b, ts, "temero", "clave12345")

	res, err := a.PostForm(ts+"/settings/sesiones", url.Values{"csrf": {token}})
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusSeeOther {
		t.Fatalf("cerrar las demás sesiones: status=%d", res.StatusCode)
	}
	if loc := res.Header.Get("Location"); loc != "/settings?tab=cuenta" {
		t.Fatalf("debería volver a la tab de cuenta, Location=%q", loc)
	}
	var got models.User
	if err := gdb.First(&got, u.ID).Error; err != nil {
		t.Fatal(err)
	}
	if got.SessionVersion != u.SessionVersion+1 {
		t.Fatalf("la versión de sesión debería subir, es %d", got.SessionVersion)
	}

	// La sesión que apretó el botón sigue viva; la otra quedó cerrada.
	html := getBody(t, a, ts+"/settings?tab=cuenta")
	if !strings.Contains(html, "cerrar las demás sesiones") {
		t.Fatal("la sesión actual debería seguir viva")
	}
	html = getBody(t, b, ts+"/")
	if strings.Contains(html, "mi perfil") {
		t.Fatal("la otra sesión debería haber quedado cerrada")
	}
	if !strings.Contains(html, "únete a cdc") {
		t.Fatal("la sesión invalidada debería verse como anónima")
	}
}

func TestSettingsPasswordWrongCurrent(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	u := models.User{Username: "temero", PasswordHash: mustHash(t, "clave12345"), CreatedAt: models.Now()}
	if err := gdb.Create(&u).Error; err != nil {
		t.Fatal(err)
	}
	token := loginAs(t, c, ts, "temero", "clave12345")

	res, err := c.PostForm(ts+"/settings/password", url.Values{
		"actual":  {"equivocada"},
		"nueva":   {"nuevaClave123"},
		"repetir": {"nuevaClave123"},
		"csrf":    {token},
	})
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusUnprocessableEntity {
		t.Fatalf("contraseña actual inválida: status=%d", res.StatusCode)
	}
	if !strings.Contains(string(body), "actual no coincide") {
		t.Fatal("debería avisar que la contraseña actual no coincide")
	}
	var got models.User
	if err := gdb.First(&got, u.ID).Error; err != nil {
		t.Fatal(err)
	}
	if got.SessionVersion != u.SessionVersion {
		t.Fatal("una contraseña actual inválida no debería tocar la sesión")
	}
}

func TestSettingsDeleteAccount(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	other, _ := newClient(t, s)
	u := models.User{Username: "temero", PasswordHash: mustHash(t, "clave12345"), CreatedAt: models.Now()}
	vecino := models.User{Username: "vecino", PasswordHash: mustHash(t, "clave12345"), CreatedAt: models.Now()}
	if err := gdb.Create(&u).Error; err != nil {
		t.Fatal(err)
	}
	if err := gdb.Create(&vecino).Error; err != nil {
		t.Fatal(err)
	}
	post := models.Post{
		AuthorID: vecino.ID, Kind: models.KindShort, Content: "post del vecino",
		Points: 1, LastCommentAt: models.Now(), CreatedAt: models.Now(),
	}
	if err := gdb.Create(&post).Error; err != nil {
		t.Fatal(err)
	}
	// El usuario a borrar votó el post del vecino y le comentó.
	if err := gdb.Create(&models.Vote{
		PostID: post.ID, UserID: u.ID, Value: 1, CreatedAt: models.Now(),
	}).Error; err != nil {
		t.Fatal(err)
	}
	comment := models.Comment{PostID: post.ID, AuthorID: u.ID, Content: "buen post", CreatedAt: models.Now()}
	if err := gdb.Create(&comment).Error; err != nil {
		t.Fatal(err)
	}
	// Un bloqueo cruzado también debe irse con la cuenta.
	if err := gdb.Create(&models.Block{
		BlockerID: u.ID, BlockedID: vecino.ID, CreatedAt: models.Now(),
	}).Error; err != nil {
		t.Fatal(err)
	}
	loginAs(t, other, ts, "vecino", "clave12345")

	token := loginAs(t, c, ts, "temero", "clave12345")
	res, err := c.PostForm(ts+"/settings/cuenta", url.Values{
		"confirmar": {"temero"},
		"csrf":      {token},
	})
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusSeeOther {
		t.Fatalf("borrar cuenta: status=%d", res.StatusCode)
	}
	if ck := cookieNamed(res, "cdc_session"); ck == nil || ck.MaxAge >= 0 {
		t.Fatalf("borrar la cuenta debería cerrar la sesión, cookie=%+v", ck)
	}

	var users int64
	gdb.Model(&models.User{}).Where("id = ?", u.ID).Count(&users)
	if users != 0 {
		t.Fatal("el usuario debería estar borrado")
	}
	var comments int64
	gdb.Model(&models.Comment{}).Where("author_id = ?", u.ID).Count(&comments)
	if comments != 0 {
		t.Fatal("los comentarios del usuario deberían estar borrados")
	}
	var prefsRows int64
	gdb.Model(&models.UserPrefs{}).Where("user_id = ?", u.ID).Count(&prefsRows)
	if prefsRows != 0 {
		t.Fatal("las preferencias del usuario deberían estar borradas")
	}
	var blockRows int64
	gdb.Model(&models.Block{}).
		Where("blocker_id = ? OR blocked_id = ?", u.ID, u.ID).Count(&blockRows)
	if blockRows != 0 {
		t.Fatal("los bloqueos del usuario deberían estar borrados")
	}
	// Los puntos denormalizados del post ajeno vuelven a cero.
	var got models.Post
	if err := gdb.First(&got, post.ID).Error; err != nil {
		t.Fatal(err)
	}
	if got.Points != 0 {
		t.Fatalf("el voto borrado debería descontar el punto, points=%d", got.Points)
	}
	html := getBody(t, other, ts+postPath(post.ID))
	if !strings.Contains(html, "post del vecino") {
		t.Fatal("el post del vecino debería seguir en pie")
	}
	// La cuenta borrada no puede volver a entrar.
	res = postLogin(t, c, ts, "temero", "clave12345")
	if res.StatusCode != stdhttp.StatusUnprocessableEntity {
		t.Fatalf("el usuario borrado no debería poder entrar, status=%d", res.StatusCode)
	}
}

func TestSettingsDeleteAccountNeedsConfirmation(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	u := models.User{Username: "temero", PasswordHash: mustHash(t, "clave12345"), CreatedAt: models.Now()}
	if err := gdb.Create(&u).Error; err != nil {
		t.Fatal(err)
	}
	token := loginAs(t, c, ts, "temero", "clave12345")

	res, err := c.PostForm(ts+"/settings/cuenta", url.Values{"confirmar": {"otro"}, "csrf": {token}})
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusUnprocessableEntity {
		t.Fatalf("confirmación inválida: status=%d", res.StatusCode)
	}
	var count int64
	gdb.Model(&models.User{}).Where("id = ?", u.ID).Count(&count)
	if count != 1 {
		t.Fatal("la cuenta no debería borrarse sin confirmación")
	}
}

func TestSettingsExport(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	u := models.User{Username: "temero", PasswordHash: mustHash(t, "clave12345"), Bio: "hola", CreatedAt: models.Now()}
	if err := gdb.Create(&u).Error; err != nil {
		t.Fatal(err)
	}
	seedPost(t, gdb, u.ID, "short", "", "mi post", 1, 0)
	loginAs(t, c, ts, "temero", "clave12345")

	res, err := c.Get(ts + "/settings/datos")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusOK {
		t.Fatalf("exportar: status=%d", res.StatusCode)
	}
	if !strings.Contains(res.Header.Get("Content-Disposition"), "cdc-temero.json") {
		t.Fatalf("falta el nombre del archivo: %q", res.Header.Get("Content-Disposition"))
	}
	if strings.Contains(string(body), "password") {
		t.Fatal("la exportación no debería incluir el hash de la contraseña")
	}
	var data struct {
		Username string `json:"username"`
		Posts    []struct {
			Content string `json:"Content"`
		} `json:"posts"`
	}
	if err := json.Unmarshal(body, &data); err != nil {
		t.Fatal(err)
	}
	if data.Username != "temero" || len(data.Posts) != 1 || data.Posts[0].Content != "mi post" {
		t.Fatalf("exportación inesperada: %+v", data)
	}
}

func TestSettingsAccountRequiresLogin(t *testing.T) {
	s, _ := newTestServer(t)
	c, ts := newClient(t, s)
	for _, path := range []string{"/settings/perfil", "/settings/password", "/settings/sesiones", "/settings/cuenta"} {
		res, err := c.PostForm(ts+path, withCSRF(t, c, ts, nil))
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != stdhttp.StatusSeeOther {
			t.Fatalf("%s sin sesión debería redirigir al login, status=%d", path, res.StatusCode)
		}
		if loc := res.Header.Get("Location"); !strings.HasPrefix(loc, "/login?next=") {
			t.Fatalf("%s debería redirigir a /login con next, Location=%q", path, loc)
		}
	}
	res, err := c.Get(ts + "/settings/datos")
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusSeeOther {
		t.Fatalf("/settings/datos sin sesión debería redirigir, status=%d", res.StatusCode)
	}
}

func TestSettingsAccountCSRF(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	u := models.User{Username: "temero", PasswordHash: mustHash(t, "clave12345"), CreatedAt: models.Now()}
	if err := gdb.Create(&u).Error; err != nil {
		t.Fatal(err)
	}
	loginAs(t, c, ts, "temero", "clave12345")

	for _, path := range []string{"/settings/perfil", "/settings/password", "/settings/sesiones", "/settings/cuenta"} {
		res, err := c.PostForm(ts+path, url.Values{"csrf": {"invalido"}})
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != stdhttp.StatusForbidden {
			t.Fatalf("%s con csrf inválido debería dar 403, status=%d", path, res.StatusCode)
		}
	}
	var count int64
	gdb.Model(&models.User{}).Where("id = ?", u.ID).Count(&count)
	if count != 1 {
		t.Fatal("la cuenta no debería borrarse con csrf inválido")
	}
}
