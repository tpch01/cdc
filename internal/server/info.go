package server

import "net/http"

var infoPages = []struct {
	Path     string
	Template string
	Title    string
}{
	{"/bienvenida", "bienvenida", "bienvenida"},
	{"/faq", "faq", "faq"},
	{"/reglas", "reglas", "reglas"},
	{"/soporte", "soporte", "soporte"},
	{"/acerca", "acerca", "acerca"},
	{"/legal", "legal", "legal"},
	{"/noticias", "noticias", "noticias"},
	{"/blog", "blog", "blog"},
}

func (s *Server) registerInfoRoutes(mux *http.ServeMux) {
	for _, p := range infoPages {
		mux.HandleFunc("GET "+p.Path, func(w http.ResponseWriter, r *http.Request) {
			page := s.page(r, p.Title)
			page.Layout = layoutDocumento
			s.render(w, r, p.Template, page, http.StatusOK)
		})
	}
}
