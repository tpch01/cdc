package server

import (
	"net/http"

	"cdc/internal/auth"
	"cdc/internal/models"
)

const siteDescription = "cdc — comunidad retro: posts cortos, posts largos, puntos y comunidades."

func (s *Server) page(r *http.Request, title string) Page {
	return Page{
		Title:       title,
		User:        ctxUser(r),
		CSRF:        tokenOf(s.secret, currentUserID(r)),
		Query:       r.URL.Query().Get("q"),
		Description: siteDescription,
		Communities: s.communities(),
	}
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
