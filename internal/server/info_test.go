package server_test

import (
	"io"
	stdhttp "net/http"
	"strings"
	"testing"
)

func TestInfoPages(t *testing.T) {
	s, _ := newTestServer(t)
	c, ts := newClient(t, s)

	cases := []struct {
		path string
		want string
	}{
		{"/bienvenida", "cómo participar"},
		{"/faq", "preguntas frecuentes"},
		{"/reglas", "Respeto"},
		{"/soporte", "contacto"},
		{"/acerca", "cómo está hecho"},
		{"/legal", "privacidad"},
		{"/noticias", "beta abierta"},
		{"/blog", "tablón retro"},
	}
	for _, tc := range cases {
		t.Run(tc.path, func(t *testing.T) {
			res, err := c.Get(ts + tc.path)
			if err != nil {
				t.Fatal(err)
			}
			body, _ := io.ReadAll(res.Body)
			res.Body.Close()
			if res.StatusCode != stdhttp.StatusOK {
				t.Errorf("status=%d", res.StatusCode)
			}
			if !strings.Contains(string(body), tc.want) {
				t.Errorf("debería contener %q", tc.want)
			}
		})
	}
}

func TestFooterLinks(t *testing.T) {
	s, _ := newTestServer(t)
	c, ts := newClient(t, s)
	res, err := c.Get(ts + "/")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	for _, link := range []string{"/bienvenida", "/faq", "/reglas", "/soporte", "/acerca", "/legal", "/noticias", "/blog"} {
		if !strings.Contains(string(body), `href="`+link+`"`) {
			t.Errorf("el footer debería enlazar %s", link)
		}
	}
	if !strings.Contains(string(body), "todos los derechos reservados") {
		t.Error("el footer debería tener el copyright")
	}
}
