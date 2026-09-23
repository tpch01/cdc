package server

import (
	"net/http"
	"net/url"
	"strings"

	"gorm.io/gorm"

	"cdc/internal/models"
)

// searchMinRunes es el mínimo para buscar (página y sugerencias).
const searchMinRunes = 2

// suggestLimit es cuántos usuarios y posts muestra el dropdown del header.
const suggestLimit = 5

func likeEscape(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `%`, `\%`)
	s = strings.ReplaceAll(s, `_`, `\_`)
	return s
}

// searchUsersPage devuelve una página de usuarios que matchean la query ya
// escapada, sin los bloqueados.
func (s *Server) searchUsersPage(esc string, uid uint, page, limit int) ([]models.User, int64, error) {
	base := func() *gorm.DB {
		return visibleUsers(s.db.Model(&models.User{}), uid).
			Where("username LIKE ? ESCAPE '\\'", esc)
	}
	var total int64
	if err := base().Count(&total).Error; err != nil {
		return nil, 0, err
	}
	offset := (page - 1) * limit
	if offset >= int(total) {
		return []models.User{}, total, nil
	}
	var users []models.User
	if err := base().Order("username ASC").Limit(limit).Offset(offset).
		Find(&users).Error; err != nil {
		return nil, 0, err
	}
	return users, total, nil
}

func (s *Server) handleSearch(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	tipo := r.URL.Query().Get("tipo")
	if tipo != "usuarios" {
		tipo = "posts"
	}
	data := SearchData{Page: s.page(r, "buscar"), Tab: tipo}
	data.Query = q
	if err := s.siteSidebarData(r, &data.Page); err != nil {
		s.serverError(w, r, err)
		return
	}
	if len([]rune(q)) < searchMinRunes {
		data.TooShort = true
		s.render(w, r, "search", data, http.StatusOK)
		return
	}
	esc := "%" + likeEscape(q) + "%"
	uid := currentUserID(r)
	page := parsePage(r)
	limit := limitOf(r)

	// La tab de usuarios pagina como cualquier lista; la de posts muestra los
	// primeros usuarios como pista y pagina los posts.
	if tipo == "usuarios" {
		users, total, err := s.searchUsersPage(esc, uid, page, limit)
		if err != nil {
			s.serverError(w, r, err)
			return
		}
		p := pagination(page, total, limit, searchUsersURL(q))
		if page > p.TotalPages {
			s.notFound(w, r)
			return
		}
		data.Users = users
		data.UserTotal = total
		data.Pagination = p
		s.render(w, r, "search", data, http.StatusOK)
		return
	}

	users, userTotal, err := s.searchUsersPage(esc, uid, 1, 10)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	data.Users = users
	data.UserTotal = userTotal

	base := func() *gorm.DB {
		return visiblePosts(s.db.Model(&models.Post{}).
			Where("content LIKE ? ESCAPE '\\' OR title LIKE ? ESCAPE '\\'", esc, esc).
			Order("created_at DESC, id DESC"), uid)
	}
	posts, total, err := paginate[models.Post](sameQuery(base), page, limit)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	data.Pagination = pagination(page, total, limit, searchURL(q))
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

// searchUsersURL es la base del pager de la tab de usuarios.
func searchUsersURL(q string) string {
	return "/buscar?" + url.Values{"q": {q}, "tipo": {"usuarios"}}.Encode()
}

// handleSearchSuggestions alimenta el dropdown del buscador del header: hasta
// suggestLimit usuarios y posts, o un cuerpo vacío si la query es muy corta
// (así el contenedor queda :empty y el dropdown no se muestra).
func (s *Server) handleSearchSuggestions(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if len([]rune(q)) < searchMinRunes {
		w.WriteHeader(http.StatusOK)
		return
	}
	esc := "%" + likeEscape(q) + "%"
	out := SearchSuggestion{Query: q}
	if err := visibleUsers(s.db.Model(&models.User{}), currentUserID(r)).
		Where("username LIKE ? ESCAPE '\\'", esc).
		Order("username ASC").Limit(suggestLimit).Find(&out.Users).Error; err != nil {
		s.serverError(w, r, err)
		return
	}
	var rows []struct {
		ID      uint
		Title   string
		Content string
	}
	pq := s.db.Model(&models.Post{}).
		Select("id, title, content").
		Where("content LIKE ? ESCAPE '\\' OR title LIKE ? ESCAPE '\\'", esc, esc).
		Order("created_at DESC, id DESC").
		Limit(suggestLimit)
	if err := visiblePosts(pq, currentUserID(r)).Scan(&rows).Error; err != nil {
		s.serverError(w, r, err)
		return
	}
	for _, row := range rows {
		title := row.Title
		if title == "" {
			title = preview(row.Content, 60)
		}
		out.Posts = append(out.Posts, SuggestPost{ID: row.ID, Title: title})
	}
	s.renderPartial(w, r, "suggestions", out, http.StatusOK)
}
