package server

import (
	"log"
	"net/http"
)

// notFound renderiza la página 404 sin consultar la base.
func (s *Server) notFound(w http.ResponseWriter, r *http.Request) {
	s.renderError(
		w, r,
		http.StatusNotFound,
		"esa página no existe",
	)
}

// serverError loguea el error y renderiza la página 500.
func (s *Server) serverError(w http.ResponseWriter, r *http.Request, err error) {
	log.Printf("%s %s: %v", r.Method, r.URL.Path, err)
	s.renderError(
		w, r,
		http.StatusInternalServerError,
		"algo salió mal",
	)
}

func (s *Server) renderError(w http.ResponseWriter, r *http.Request, code int, msg string) {
	// En peticiones htmx los 4xx/5xx no se swapean: devolvemos el mensaje
	// plano para que el listener de htmx-errors.js lo muestre en un toast.
	if r.Header.Get("HX-Request") != "" {
		http.Error(w, msg, code)
		return
	}
	// barePage garantiza que la página de error herede paleta, modo, usuario y
	// CSRF igual que cualquier otra vista; el layout auth la deja sin rails.
	page := s.barePage(r, "error")
	page.Layout = layoutAuth
	s.render(w, r, "error", ErrorData{Page: page, Code: code, Message: msg}, code)
}
