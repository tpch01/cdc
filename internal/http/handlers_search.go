package http

import (
	"net/http"
	"strings"

	"cdc/internal/models"
)

type SearchData struct {
	Page
	Query    string
	TooShort bool
	Users    []models.User
	Posts    []FeedPost
}

func likeEscape(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `%`, `\%`)
	s = strings.ReplaceAll(s, `_`, `\_`)
	return s
}

func (s *Server) handleSearch(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	data := SearchData{Page: s.page(w, r, "buscar"), Query: q}
	if len([]rune(q)) < 2 {
		data.TooShort = true
		s.render(w, r, "search", data, http.StatusOK)
		return
	}
	esc := "%" + likeEscape(q) + "%"
	uid := currentUserID(r)

	s.db.Where("username LIKE ? ESCAPE '\\'", esc).
		Order("username ASC").Limit(10).Find(&data.Users)

	var posts []models.Post
	s.db.Where("content LIKE ? ESCAPE '\\' OR title LIKE ? ESCAPE '\\'", esc, esc).
		Order("created_at DESC, id DESC").Limit(20).Find(&posts)
	data.Posts = s.enrich(posts, uid)

	s.render(w, r, "search", data, http.StatusOK)
}