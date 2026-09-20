package server

import (
	"html/template"
	"log"
	"net/http"
	"strconv"

	"cdc/web"
)

func newTemplates() (map[string]*template.Template, error) {
	funcs := template.FuncMap{
		"relTime":   relTime,
		"absTime":   absTime,
		"num":       num,
		"add":       func(a, b int) int { return a + b },
		"avatar":    func(u string) string { return "/avatars/" + u + ".svg" },
		"cover":     func(id uint) string { return "/covers/" + strconv.FormatUint(uint64(id), 10) + ".svg" },
		"preview":   preview,
		"dict":      dict,
		"rank":      rankName,
		"rankClass": rankClass,
		"body":      formatBody,
	}
	pages := []string{
		"index", "login", "register", "post", "profile", "community", "search",
		"error", "tops", "communities", "bienvenida", "faq", "reglas", "soporte",
		"acerca", "legal", "noticias", "blog", "settings",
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
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if err := t.ExecuteTemplate(w, "layout", data); err != nil {
		log.Printf("render %s: %v", name, err)
		http.Error(w, "error al renderizar", http.StatusInternalServerError)
	}
}

func (s *Server) renderPartial(w http.ResponseWriter, r *http.Request, name string, data any, status int) {
	t, ok := s.tmpls["index"]
	if !ok {
		http.Error(w, "plantilla desconocida", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if err := t.ExecuteTemplate(w, name, data); err != nil {
		log.Printf("render partial %s: %v", name, err)
		http.Error(w, "error al renderizar", http.StatusInternalServerError)
	}
}
