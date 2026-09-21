package server

import (
	"net/http"
	"net/url"
	"strings"

	"gorm.io/gorm"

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
	if err := s.siteSidebarData(r, &data.Page); err != nil {
		s.serverError(w, r, err)
		return
	}
	if len([]rune(q)) < 2 {
		data.TooShort = true
		s.render(w, r, "search", data, http.StatusOK)
		return
	}
	esc := "%" + likeEscape(q) + "%"
	uid := currentUserID(r)
	page := parsePage(r)

	if err := s.db.Where("username LIKE ? ESCAPE '\\'", esc).
		Order("username ASC").Limit(10).Find(&data.Users).Error; err != nil {
		s.serverError(w, r, err)
		return
	}

	base := func() *gorm.DB {
		pq := s.db.Model(&models.Post{}).
			Where("content LIKE ? ESCAPE '\\' OR title LIKE ? ESCAPE '\\'", esc, esc).
			Order("created_at DESC, id DESC")
		if uid != 0 {
			pq = pq.Where("posts.id NOT IN (SELECT post_id FROM hidden_posts WHERE user_id = ?)", uid)
		}
		return pq
	}
	posts, total, err := paginate[models.Post](sameQuery(base), page, feedLimit)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	data.Pagination = pagination(page, total, feedLimit, searchURL(q))
	if page > data.Pagination.TotalPages {
		s.notFound(w, r)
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

// searchURL es la base del pager de búsqueda: conserva q codificado para que
// espacios y & no rompan los links.
func searchURL(q string) string {
	return "/buscar?" + url.Values{"q": {q}}.Encode()
}
