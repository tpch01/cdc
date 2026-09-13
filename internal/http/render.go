package http

import (
	"errors"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"cdc/internal/auth"
	"cdc/internal/models"
	"cdc/web"
)

type Page struct {
	Title       string
	User        *models.User
	CSRF        string
	Query       string
	Communities []models.Community
}

func newTemplates() (map[string]*template.Template, error) {
	funcs := template.FuncMap{
		"relTime": relTime,
		"num":     num,
		"avatar":  func(u string) string { return "/avatars/" + u + ".svg" },
		"preview": preview,
		"dict":    dict,
	}
	pages := []string{"index", "login", "register", "post", "profile", "community", "search"}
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

func (s *Server) page(w http.ResponseWriter, r *http.Request, title string) Page {
	p := Page{
		Title: title,
		User:  ctxUser(r),
		CSRF:  tokenOf(s.secret, currentUserID(r)),
		Query: r.URL.Query().Get("q"),
	}
	s.db.Order("name ASC").Limit(50).Find(&p.Communities)
	return p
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

func tokenOf(secret []byte, uid uint) string { return auth.CSRFToken(secret, uid) }

func currentUserID(r *http.Request) uint {
	if u := ctxUser(r); u != nil {
		return u.ID
	}
	return 0
}

func relTime(unix int64) string {
	d := time.Since(time.Unix(unix, 0))
	switch {
	case d < time.Minute:
		return "ahora"
	case d < time.Hour:
		return fmt.Sprintf("hace %d min", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("hace %d h", int(d.Hours()))
	case d < 30*24*time.Hour:
		return fmt.Sprintf("hace %d d", int(d.Hours()/24))
	default:
		return time.Unix(unix, 0).Format("02/01/2006")
	}
}

func num(v any) string {
	var n int64
	switch x := v.(type) {
	case int:
		n = int64(x)
	case int64:
		n = x
	case uint:
		n = int64(x)
	case uint64:
		n = int64(x)
	default:
		return fmt.Sprintf("%v", v)
	}
	neg := n < 0
	if neg {
		n = -n
	}
	s := strconv.FormatInt(n, 10)
	parts := make([]string, 0, len(s)/3+1)
	for len(s) > 3 {
		parts = append([]string{s[len(s)-3:]}, parts...)
		s = s[:len(s)-3]
	}
	parts = append([]string{s}, parts...)
	out := strings.Join(parts, ".")
	if neg {
		return "-" + out
	}
	return out
}

func preview(s string, n int) string {
	runes := []rune(s)
	if len(runes) <= n {
		return s
	}
	return string(runes[:n]) + "…"
}

func dict(values ...any) (map[string]any, error) {
	if len(values)%2 != 0 {
		return nil, errors.New("dict: cantidad impar de argumentos")
	}
	m := make(map[string]any, len(values)/2)
	for i := 0; i < len(values); i += 2 {
		key, ok := values[i].(string)
		if !ok {
			return nil, errors.New("dict: claves deben ser strings")
		}
		m[key] = values[i+1]
	}
	return m, nil
}