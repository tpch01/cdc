package server

import (
	"net/http"

	"cdc/internal/models"
)

func (s *Server) handleTops(w http.ResponseWriter, r *http.Request) {
	uid := currentUserID(r)
	var posts []models.Post
	if err := s.db.Order("points DESC, id DESC").Limit(50).Find(&posts).Error; err != nil {
		s.serverError(w, r, err)
		return
	}
	enriched, err := s.enrich(posts, uid)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	users, err := s.topUsers(50)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	data := TopsData{
		Page:  s.page(r, "tops"),
		Posts: enriched,
		Users: users,
	}
	data.Nav = "tops"
	s.render(w, r, "tops", data, http.StatusOK)
}
