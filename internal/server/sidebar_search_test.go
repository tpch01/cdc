package server_test

import (
	"io"
	stdhttp "net/http"
	"strings"
	"testing"

	"cdc/internal/models"
)

func TestSearchUsersAndPosts(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	au := seedUser(t, gdb, "damasko")
	seedPost(t, gdb, au, "short", "", "palabrita rara en el post", 1, 0)
	seedPost(t, gdb, au, "long", "Otro título", "sin coincidencia", 1, 0)

	res, err := c.Get(ts + "/buscar?q=palabrita")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusOK {
		t.Fatalf("buscar: status=%d", res.StatusCode)
	}
	if !strings.Contains(string(body), "palabrita rara en el post") {
		t.Fatal("debería encontrar el post por contenido")
	}
	if strings.Contains(string(body), "sin coincidencia") {
		t.Fatal("no debería mostrar posts que no coinciden")
	}

	res, _ = c.Get(ts + "/buscar?q=damasko")
	body, _ = io.ReadAll(res.Body)
	res.Body.Close()
	if !strings.Contains(string(body), "@damasko") {
		t.Fatal("debería encontrar al usuario por username")
	}
}

func TestSearchTooShort(t *testing.T) {
	s, _ := newTestServer(t)
	c, ts := newClient(t, s)
	res, _ := c.Get(ts + "/buscar?q=a")
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if !strings.Contains(string(body), "2 caracteres") {
		t.Fatal("búsqueda de 1 carácter debería avisar el mínimo")
	}
}

func TestCommunityFollowToggle(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	com := models.Community{Slug: "juegos", Name: "Juegos", CreatedAt: models.Now()}
	if err := gdb.Create(&com).Error; err != nil {
		t.Fatal(err)
	}
	gdb.Create(&models.User{Username: "fansite", PasswordHash: mustHash(t, "clave12345"), CreatedAt: models.Now()})
	token := loginAs(t, c, ts, "fansite", "clave12345")

	post := func() (int, string) {
		req, _ := stdhttp.NewRequest("POST", ts+"/c/juegos/follow", strings.NewReader("csrf="+token))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		res, err := c.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		body, _ := io.ReadAll(res.Body)
		res.Body.Close()
		return res.StatusCode, string(body)
	}

	st, body := post()
	if st != stdhttp.StatusOK || !strings.Contains(body, "siguiendo") {
		t.Fatalf("seguir comunidad: status=%d body=%.200s", st, body)
	}
	var n int64
	gdb.Model(&models.CommunityFollow{}).
		Where("user_id = ? AND community_id = ?", mustUserID(t, gdb, "fansite"), com.ID).Count(&n)
	if n != 1 {
		t.Fatalf("community_follows debería tener 1 fila, tiene %d", n)
	}

	st, body = post()
	if st != stdhttp.StatusOK || !strings.Contains(body, "+ seguir") {
		t.Fatalf("dejar de seguir comunidad: status=%d body=%.200s", st, body)
	}
	gdb.Model(&models.CommunityFollow{}).
		Where("user_id = ? AND community_id = ?", mustUserID(t, gdb, "fansite"), com.ID).Count(&n)
	if n != 0 {
		t.Fatalf("el follow de comunidad debería haberse borrado, hay %d", n)
	}
}

func TestCommunityFollowRequiresLogin(t *testing.T) {
	s, _ := newTestServer(t)
	c, ts := newClient(t, s)
	res, err := c.PostForm(ts+"/c/juegos/follow", nil)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != stdhttp.StatusUnauthorized {
		t.Fatalf("seguir comunidad sin login debería dar 401, status=%d", res.StatusCode)
	}
}

func TestSidebarShowsFollowing(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	gdb.Create(&models.User{Username: "yo", PasswordHash: mustHash(t, "clave12345"), CreatedAt: models.Now()})
	gdb.Create(&models.User{Username: "seguidito", PasswordHash: "x", CreatedAt: models.Now()})
	loginAs(t, c, ts, "yo", "clave12345")

	var yo, seg models.User
	gdb.Where("username = ?", "yo").First(&yo)
	gdb.Where("username = ?", "seguidito").First(&seg)
	gdb.Create(&models.Follow{FollowerID: yo.ID, FolloweeID: seg.ID, CreatedAt: models.Now()})

	res, _ := c.Get(ts + "/")
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if !strings.Contains(string(body), "siguiendo") || !strings.Contains(string(body), "@seguidito") {
		t.Fatal("el sidebar debería mostrar al usuario seguido")
	}
}

func TestHomeShowsCommunities(t *testing.T) {
	s, gdb := newTestServer(t)
	c, ts := newClient(t, s)
	gdb.Create(&models.Community{Slug: "juegos", Name: "Juegos", CreatedAt: models.Now()})

	res, _ := c.Get(ts + "/")
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if !strings.Contains(string(body), "#Juegos") {
		t.Fatal("el home debería listar las comunidades en sidebar y footer")
	}
}
