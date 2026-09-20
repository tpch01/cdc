package server

import (
	"log"
	"net/http"

	"cdc/internal/auth"
	"cdc/internal/models"
)

const siteDescription = "cdc — comunidad retro: posts cortos, posts largos, puntos y comunidades."

func (s *Server) page(r *http.Request, title string) Page {
	p := Page{
		Title:       title,
		User:        ctxUser(r),
		CSRF:        tokenOf(s.secret, currentUserID(r)),
		Query:       r.URL.Query().Get("q"),
		Description: siteDescription,
		Communities: s.communities(),
		Theme:       themeOf(r),
		Tema:        temaOf(r),
	}
	if err := s.userSidebarData(currentUserID(r), &p.Sidebar); err != nil {
		log.Printf("page %s: rail usuario: %v", r.URL.Path, err)
	}
	return p
}

func (s *Server) communities() []models.Community {
	var cs []models.Community
	s.db.Order("name ASC").Limit(50).Find(&cs)
	return cs
}

func tokenOf(secret []byte, uid uint) string { return auth.CSRFToken(secret, uid) }

func currentUserID(r *http.Request) uint {
	if u := ctxUser(r); u != nil {
		return u.ID
	}
	return 0
}
