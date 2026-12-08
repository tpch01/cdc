package server

import (
	"bytes"
	"html/template"
	"log"
	"net/http"
	"strconv"

	"cdc/web"
)

// pages son las páginas que tienen su propio set de templates (base + página
// + partials). Un test de consistencia verifica que no falte ninguna.
var pages = []string{
	"feed", "login", "register", "post", "profile", "community", "search",
	"error", "popular", "communities", "bienvenida", "faq", "reglas", "soporte",
	"acerca", "legal", "noticias", "blog", "settings", "notifications",
	"messages", "conversation", "post_edit", "moderacion",
}

func newTemplates() (map[string]*template.Template, error) {
	funcs := template.FuncMap{
		"relTime":    relTime,
		"absTime":    absTime,
		"dateOnly":   dateOnly,
		"plural":     plural,
		"num":        num,
		"add":        func(a, b int) int { return a + b },
		"avatar":     func(u string) string { return "/avatars/" + u + ".svg" },
		"cover":      func(id uint) string { return "/covers/" + strconv.FormatUint(uint64(id), 10) + ".svg" },
		"preview":    preview,
		"dict":       dict,
		"rank":       rankName,
		"rankClass":  rankClass,
		"onoff":      onoff,
		"body":       formatBody,
		"bodyIn":     formatBodyIn,
		"commentURL": commentPermalink,
	}
	out := make(map[string]*template.Template, len(pages))
	for _, p := range pages {
		t, err := template.New("cdc").Funcs(funcs).ParseFS(web.Templates,
			"templates/base.html",
			"templates/"+p+".html",
			"templates/partials/*.html")
		if err != nil {
			return nil, err
		}
		out[p] = t
	}
	return out, nil
}

func (s *Server) render(w http.ResponseWriter, r *http.Request, name string, data any, status int) {
	t, ok := s.tmpls[name]
	if !ok {
		http.Error(w, "plantilla desconocida", http.StatusInternalServerError)
		return
	}
	var buf bytes.Buffer
	if err := t.ExecuteTemplate(&buf, "layout", data); err != nil {
		log.Printf("render %s: %v", name, err)
		http.Error(w, "error al renderizar", http.StatusInternalServerError)
		return
	}
	s.setCSRFCookie(w, r)
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if _, err := buf.WriteTo(w); err != nil {
		log.Printf("render %s: escribir respuesta: %v", name, err)
	}
}

func (s *Server) renderPartial(w http.ResponseWriter, r *http.Request, name string, data any, status int) {
	t, ok := s.tmpls["feed"]
	if !ok {
		http.Error(w, "plantilla desconocida", http.StatusInternalServerError)
		return
	}
	var buf bytes.Buffer
	if err := t.ExecuteTemplate(&buf, name, data); err != nil {
		log.Printf("render partial %s: %v", name, err)
		http.Error(w, "error al renderizar", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if _, err := buf.WriteTo(w); err != nil {
		log.Printf("render partial %s: escribir respuesta: %v", name, err)
	}
}
