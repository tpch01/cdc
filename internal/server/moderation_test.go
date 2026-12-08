package server_test

import (
	stdhttp "net/http"
	"net/url"
	"strings"
	"testing"

	"cdc/internal/models"
)

func TestModerationAdminDeletesAnyPost(t *testing.T) {
	s, gdb := newTestServer(t)
	autor, ts, _, autorID := loginUser(t, s, gdb, "autor")
	postID := seedPost(t, gdb, autorID, "short", "", "post reportable", 1, 0)

	bystander, tsB, _, _ := loginUser(t, s, gdb, "bystander")
	res, err := bystander.PostForm(tsB+"/posts/"+itoa(postID)+"/delete", url.Values{
		"confirmar": {"borrar"},
	})
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusForbidden {
		t.Fatalf("sin csrf debería dar 403, status=%d", res.StatusCode)
	}

	// Un tercero con csrf válido no puede borrar un post ajeno.
	tokenBystander := homeCSRF(t, bystander, tsB)
	res, err = bystander.PostForm(tsB+"/posts/"+itoa(postID)+"/delete", url.Values{
		"confirmar": {"borrar"}, "csrf": {tokenBystander},
	})
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusNotFound {
		t.Fatalf("borrar un post ajeno debería dar 404, status=%d", res.StatusCode)
	}

	// El admin sí, sin ser el autor.
	admin, tsA, tokenA, adminID := loginUser(t, s, gdb, "mod")
	if err := gdb.Model(&models.User{}).Where("id = ?", adminID).Update("is_admin", true).Error; err != nil {
		t.Fatal(err)
	}
	res, err = admin.PostForm(tsA+"/posts/"+itoa(postID)+"/delete", url.Values{
		"confirmar": {"borrar"}, "csrf": {tokenA},
	})
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusSeeOther {
		t.Fatalf("el admin debería poder borrar, status=%d", res.StatusCode)
	}
	var n int64
	gdb.Model(&models.Post{}).Count(&n)
	if n != 0 {
		t.Fatalf("el post debería estar borrado, quedan %d", n)
	}

	// El header muestra moderación solo para admins.
	adminHTML := getBody(t, admin, tsA+"/")
	if !strings.Contains(adminHTML, `href="/moderacion"`) {
		t.Error("el admin debería ver el link a moderación")
	}
	autorHTML := getBody(t, autor, ts+"/")
	if strings.Contains(autorHTML, `href="/moderacion"`) {
		t.Error("un usuario común no debería ver el link a moderación")
	}
}

// El autor borra su comentario y el admin puede borrar cualquiera.
func TestCommentDelete(t *testing.T) {
	s, gdb := newTestServer(t)
	autor, ts, token, autorID := loginUser(t, s, gdb, "autor2")
	postID := seedPost(t, gdb, autorID, "short", "", "post con comentarios", 1, 0)

	comentarista, tsC, tokenC, _ := loginUser(t, s, gdb, "comentarista")
	propio := commentOn(t, comentarista, tsC, tokenC, postID, 0, "comentario propio")
	ajeno := commentOn(t, autor, ts, token, postID, 0, "comentario ajeno")

	// El dueño del comentario lo borra.
	res, err := comentarista.PostForm(tsC+"/comments/"+itoa(propio)+"/delete", url.Values{
		"csrf": {tokenC},
	})
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusSeeOther {
		t.Fatalf("borrar el comentario propio debería redirigir, status=%d", res.StatusCode)
	}
	var cm models.Comment
	if err := gdb.First(&cm, propio).Error; err == nil {
		t.Fatal("el comentario propio debería estar borrado")
	}

	// El admin borra el ajeno; un tercero no.
	admin, tsA, tokenA, adminID := loginUser(t, s, gdb, "mod2")
	if err := gdb.Model(&models.User{}).Where("id = ?", adminID).Update("is_admin", true).Error; err != nil {
		t.Fatal(err)
	}
	res, err = comentarista.PostForm(tsC+"/comments/"+itoa(ajeno)+"/delete", url.Values{"csrf": {tokenC}})
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusNotFound {
		t.Fatalf("un tercero no debería borrar comentarios ajenos, status=%d", res.StatusCode)
	}
	res, err = admin.PostForm(tsA+"/comments/"+itoa(ajeno)+"/delete", url.Values{"csrf": {tokenA}})
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusSeeOther {
		t.Fatalf("el admin debería borrar el comentario ajeno, status=%d", res.StatusCode)
	}
	if err := gdb.First(&cm, ajeno).Error; err == nil {
		t.Fatal("el comentario ajeno debería estar borrado")
	}
}

// Reportar es idempotente por usuario y objeto; la cola es solo para admins.
func TestReportsFlow(t *testing.T) {
	s, gdb := newTestServer(t)
	autor, tsAutor, tokenAutor, autorID := loginUser(t, s, gdb, "autor3")
	postID := seedPost(t, gdb, autorID, "short", "", "post reportado", 1, 0)

	reporter, tsR, tokenR, _ := loginUser(t, s, gdb, "reporter")
	reportPath := "/posts/" + itoa(postID) + "/report"
	for i := 0; i < 2; i++ {
		res, err := reporter.PostForm(tsR+reportPath, url.Values{
			"motivo": {"spam"}, "csrf": {tokenR},
		})
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != stdhttp.StatusSeeOther {
			t.Fatalf("reporte %d: status=%d", i+1, res.StatusCode)
		}
	}
	var reports int64
	gdb.Model(&models.Report{}).Count(&reports)
	if reports != 1 {
		t.Fatalf("reportar dos veces debería dejar 1 reporte, hay %d", reports)
	}

	// Reportarse a uno mismo no crea nada.
	res, err := autor.PostForm(tsAutor+reportPath, url.Values{
		"motivo": {"mío"}, "csrf": {tokenAutor},
	})
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	gdb.Model(&models.Report{}).Count(&reports)
	if reports != 1 {
		t.Fatalf("el autor no debería poder reportarse, hay %d reportes", reports)
	}

	// La cola: anónimo va al login, un usuario común ve 404, el admin entra.
	anon, tsAnon := newClient(t, s)
	res, err = anon.Get(tsAnon + "/moderacion")
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusSeeOther {
		t.Fatalf("moderación sin sesión debería redirigir, status=%d", res.StatusCode)
	}
	res, err = reporter.Get(tsR + "/moderacion")
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusNotFound {
		t.Fatalf("moderación para un usuario común debería dar 404, status=%d", res.StatusCode)
	}

	admin, tsA, tokenA, adminID := loginUser(t, s, gdb, "mod3")
	if err := gdb.Model(&models.User{}).Where("id = ?", adminID).Update("is_admin", true).Error; err != nil {
		t.Fatal(err)
	}
	page := getBody(t, admin, tsA+"/moderacion")
	for _, want := range []string{"@reporter", "spam", "post reportado", "borrar contenido", "descartar"} {
		if !strings.Contains(page, want) {
			t.Errorf("la cola debería mostrar %q; body: %.400s", want, page)
		}
	}

	// Descartar resuelve el reporte y vacía la cola.
	var rep models.Report
	if err := gdb.First(&rep).Error; err != nil {
		t.Fatal(err)
	}
	res, err = admin.PostForm(tsA+"/moderacion/reportes/"+itoa(rep.ID)+"/descartar", url.Values{"csrf": {tokenA}})
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusSeeOther {
		t.Fatalf("descartar debería redirigir, status=%d", res.StatusCode)
	}
	gdb.Model(&models.Report{}).Where("resolved_at IS NULL").Count(&reports)
	if reports != 0 {
		t.Fatalf("no deberían quedar pendientes, hay %d", reports)
	}
	if html := getBody(t, admin, tsA+"/moderacion"); !strings.Contains(html, "no hay reportes pendientes") {
		t.Error("la cola debería quedar vacía")
	}
}

// El admin puede borrar el contenido reportado desde la cola.
func TestReportDeleteContent(t *testing.T) {
	s, gdb := newTestServer(t)
	_, _, _, autorID := loginUser(t, s, gdb, "autor4")
	postID := seedPost(t, gdb, autorID, "short", "", "post a moderar", 1, 0)

	reporter, tsR, tokenR, _ := loginUser(t, s, gdb, "reporter2")
	res, err := reporter.PostForm(tsR+"/posts/"+itoa(postID)+"/report", url.Values{
		"motivo": {"ofensivo"}, "csrf": {tokenR},
	})
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()

	admin, tsA, tokenA, adminID := loginUser(t, s, gdb, "mod4")
	if err := gdb.Model(&models.User{}).Where("id = ?", adminID).Update("is_admin", true).Error; err != nil {
		t.Fatal(err)
	}
	var rep models.Report
	if err := gdb.First(&rep).Error; err != nil {
		t.Fatal(err)
	}
	reportPath := tsA + "/moderacion/reportes/" + itoa(rep.ID)
	res, err = admin.PostForm(reportPath+"/descartar", url.Values{"csrf": {tokenA}})
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusSeeOther {
		t.Fatalf("descartar reporte: status=%d", res.StatusCode)
	}
	res, err = admin.PostForm(reportPath+"/borrar", url.Values{"csrf": {tokenA}})
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusNotFound {
		t.Fatalf("borrar mediante un reporte descartado: status=%d", res.StatusCode)
	}
	if err := gdb.First(&models.Post{}, postID).Error; err != nil {
		t.Fatalf("el post debe sobrevivir al intento de borrar: %v", err)
	}

	// Un reporte nuevo y pendiente permite moderar el mismo post.
	if err := gdb.Create(&models.Report{PostID: &postID, ReporterID: autorID, Reason: rep.Reason, CreatedAt: models.Now()}).Error; err != nil {
		t.Fatal(err)
	}
	var pending models.Report
	if err := gdb.Where("resolved_at IS NULL").First(&pending).Error; err != nil {
		t.Fatal(err)
	}
	res, err = admin.PostForm(tsA+"/moderacion/reportes/"+itoa(pending.ID)+"/borrar", url.Values{"csrf": {tokenA}})
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusSeeOther {
		t.Fatalf("borrar desde la cola debería redirigir, status=%d", res.StatusCode)
	}
	var posts, reports int64
	gdb.Model(&models.Post{}).Count(&posts)
	gdb.Model(&models.Report{}).Count(&reports)
	if posts != 0 || reports != 0 {
		t.Fatalf("post y reportes deberían quedar borrados: posts=%d reports=%d", posts, reports)
	}
}
