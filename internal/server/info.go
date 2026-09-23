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
			// Las páginas documento no renderizan el rail del usuario: no hay
			// que pagar sus queries (el card del anónimo no las necesita).
			page := s.barePage(r, p.Title)
			page.Layout = layoutDocumento
			s.render(w, r, p.Template, page, http.StatusOK)
		})
	}
}
