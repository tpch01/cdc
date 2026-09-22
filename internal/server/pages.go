package server

import (
	"log"
	"net/http"

	"cdc/internal/auth"
	"cdc/internal/models"
)

const siteDescription = "cdc — comunidad retro: posts cortos, posts largos, puntos y comunidades."

// barePage arma la Page sin datos del rail de usuario: para vistas sin
// sidebar (auth, errores) que no deben pagar sus queries.
func (s *Server) barePage(r *http.Request, title string) Page {
	return Page{
		Title:       title,
		User:        ctxUser(r),
		CSRF:        tokenOf(s.secret, currentUserID(r)),
		Query:       r.URL.Query().Get("q"),
		Description: siteDescription,
		ThemeMode:   modeOf(r),
		Palette:     paletteOf(r),
		Prefs:       prefsOf(r),
		Layout:      layoutTablon,
	}
}

func (s *Server) page(r *http.Request, title string) Page {
	p := s.barePage(r, title)
	if !p.Prefs.Rails {
		return p
	}
	if err := s.userSidebarData(currentUserID(r), &p.Sidebar); err != nil {
		log.Printf("page %s: rail usuario: %v", r.URL.Path, err)
	}
	return p
}

// communityDirectory trae todas las comunidades (nombre asc): alimenta el
// directorio de /comunidades y el bloque del rail del sitio.
func (s *Server) communityDirectory() ([]models.Community, error) {
	var cs []models.Community
	err := s.db.Order("name ASC").Find(&cs).Error
	return cs, err
}

func tokenOf(secret []byte, uid uint) string { return auth.CSRFToken(secret, uid) }

func currentUserID(r *http.Request) uint {
	if u := ctxUser(r); u != nil {
		return u.ID
	}
	return 0
}
