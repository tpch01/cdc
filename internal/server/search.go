package server

import (
	"net/http"
	"strings"

	"cdc/internal/models"
)

func likeEscape(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `%`, `\%`)
	s = strings.ReplaceAll(s, `_`, `\_`)
	return s
}

func (s *Server) handleSearch(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	data := SearchData{Page: s.page(r, "buscar")}
	data.Query = q
	if len([]rune(q)) < 2 {
		data.TooShort = true
		s.render(w, r, "search", data, http.StatusOK)
		return
	}
	esc := "%" + likeEscape(q) + "%"
	uid := currentUserID(r)

	if err := s.db.Where("username LIKE ? ESCAPE '\\'", esc).
		Order("username ASC").Limit(10).Find(&data.Users).Error; err != nil {
		s.serverError(w, r, err)
		return
	}

	var posts []models.Post
	pq := s.db.Where("content LIKE ? ESCAPE '\\' OR title LIKE ? ESCAPE '\\'", esc, esc)
	if uid != 0 {
		pq = pq.Where("posts.id NOT IN (SELECT post_id FROM hidden_posts WHERE user_id = ?)", uid)
	}
	if err := pq.Order("created_at DESC, id DESC").Limit(20).Find(&posts).Error; err != nil {
		s.serverError(w, r, err)
		return
	}
	enriched, err := s.enrich(posts, uid)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	data.Posts = enriched

	s.render(w, r, "search", data, http.StatusOK)
}
