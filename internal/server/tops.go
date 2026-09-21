package server

import (
	"net/http"
	"time"

	"gorm.io/gorm"

	"cdc/internal/models"
)

const topsLimit = 20

// topsPeriods define el selector de /tops: ventanas móviles desde ahora;
// "todo" no filtra y usa los puntos denormalizados (ADR-17).
var topsPeriods = []struct{ Key, Label string }{
	{"dia", "día"},
	{"semana", "semana"},
	{"mes", "mes"},
	{"todo", "todo"},
}

func isTopsPeriod(key string) bool {
	for _, p := range topsPeriods {
		if p.Key == key {
			return true
		}
	}
	return false
}

// topsSince devuelve el inicio de la ventana del período (0 = todo).
func topsSince(periodo string, now time.Time) int64 {
	switch periodo {
	case "dia":
		return now.Add(-24 * time.Hour).Unix()
	case "semana":
		return now.Add(-7 * 24 * time.Hour).Unix()
	case "mes":
		return now.Add(-30 * 24 * time.Hour).Unix()
	default:
		return 0
	}
}

func topsPeriodTabs(active string) []PeriodTab {
	tabs := make([]PeriodTab, 0, len(topsPeriods))
	for _, p := range topsPeriods {
		tabs = append(tabs, PeriodTab{
			Key:    p.Key,
			Label:  p.Label,
			URL:    "/tops?periodo=" + p.Key,
			Active: p.Key == active,
		})
	}
	return tabs
}

func (s *Server) handleTops(w http.ResponseWriter, r *http.Request) {
	uid := currentUserID(r)
	periodo := r.URL.Query().Get("periodo")
	if !isTopsPeriod(periodo) {
		periodo = "todo"
	}
	since := topsSince(periodo, time.Now())

	posts, err := s.topsPosts(periodo, since, uid)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	favorites, err := s.topsFavorites(periodo, since, uid)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	categories, err := s.topsCategories(periodo, since)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	users, err := s.topsUsers(periodo, since)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	data := TopsData{
		Page:       s.page(r, "tops"),
		Periodo:    periodo,
		Periodos:   topsPeriodTabs(periodo),
		Posts:      posts,
		Favorites:  favorites,
		Categories: categories,
		Users:      users,
	}
	data.Nav = "tops"
	if err := s.siteSidebarData(r, &data.Page); err != nil {
		s.serverError(w, r, err)
		return
	}
	s.render(w, r, "tops", data, http.StatusOK)
}

// postsVisibleTo excluye los posts ocultos por el usuario logueado.
func postsVisibleTo(q *gorm.DB, uid uint) *gorm.DB {
	if uid == 0 {
		return q
	}
	return q.Where("posts.id NOT IN (SELECT post_id FROM hidden_posts WHERE user_id = ?)", uid)
}

// topsPostsQuery arma el ranking de posts: para "todo" ordena por los puntos
// denormalizados (idx_posts_popular) y para el resto suma los votos dentro de
// la ventana (idx_votes_created).
func (s *Server) topsPostsQuery(periodo string, since int64, uid uint) *gorm.DB {
	if periodo == "todo" {
		q := s.db.Model(&models.Post{}).Where("posts.points > 0")
		return postsVisibleTo(q, uid).
			Order("posts.points DESC, posts.id DESC").
			Limit(topsLimit)
	}
	q := s.db.Model(&models.Post{}).
		Select("posts.*, COALESCE(SUM(votes.value), 0) AS score").
		Joins("JOIN votes ON votes.post_id = posts.id").
		Where("votes.created_at >= ?", since).
		Group("posts.id").
		Having("SUM(votes.value) > 0").
		Order("score DESC, posts.id DESC").
		Limit(topsLimit)
	return postsVisibleTo(q, uid)
}

type topsScored struct {
	models.Post
	Score int64
}

func (s *Server) topsPosts(periodo string, since int64, uid uint) ([]TopsPost, error) {
	var rows []topsScored
	if err := s.topsPostsQuery(periodo, since, uid).Scan(&rows).Error; err != nil {
		return nil, err
	}
	posts := make([]models.Post, 0, len(rows))
	for _, r := range rows {
		posts = append(posts, r.Post)
	}
	enriched, err := s.enrich(posts, uid)
	if err != nil {
		return nil, err
	}
	out := make([]TopsPost, 0, len(enriched))
	for i, fp := range enriched {
		score := rows[i].Score
		if periodo == "todo" {
			score = int64(fp.Points)
		}
		out = append(out, TopsPost{FeedPost: fp, Score: score})
	}
	return out, nil
}

// topsFavoritesQuery rankea los posts por cantidad de guardados: en el
// período cuenta solo los guardados dentro de la ventana. El listado es
// agregado: nunca expone quién guardó (ADR-17).
func (s *Server) topsFavoritesQuery(periodo string, since int64, uid uint) *gorm.DB {
	q := s.db.Model(&models.Post{}).
		Select("posts.*, COUNT(*) AS saves").
		Joins("JOIN saved_posts ON saved_posts.post_id = posts.id").
		Group("posts.id").
		Order("saves DESC, posts.id DESC").
		Limit(topsLimit)
	if periodo != "todo" {
		q = q.Where("saved_posts.created_at >= ?", since)
	}
	return postsVisibleTo(q, uid)
}

type topsSaved struct {
	models.Post
	Saves int64
}

func (s *Server) topsFavorites(periodo string, since int64, uid uint) ([]TopsFavorite, error) {
	var rows []topsSaved
	if err := s.topsFavoritesQuery(periodo, since, uid).Scan(&rows).Error; err != nil {
		return nil, err
	}
	posts := make([]models.Post, 0, len(rows))
	for _, r := range rows {
		posts = append(posts, r.Post)
	}
	enriched, err := s.enrich(posts, uid)
	if err != nil {
		return nil, err
	}
	out := make([]TopsFavorite, 0, len(enriched))
	for i, fp := range enriched {
		out = append(out, TopsFavorite{FeedPost: fp, Saves: rows[i].Saves})
	}
	return out, nil
}

// topsCategoriesQuery rankea comunidades por cantidad de posts (en el
// período, los creados dentro de la ventana).
func (s *Server) topsCategoriesQuery(periodo string, since int64) *gorm.DB {
	q := s.db.Model(&models.Community{}).
		Select("communities.*, COUNT(posts.id) AS posts").
		Joins("JOIN posts ON posts.community_id = communities.id").
		Group("communities.id").
		Order("posts DESC, communities.name ASC").
		Limit(topsLimit)
	if periodo != "todo" {
		q = q.Where("posts.created_at >= ?", since)
	}
	return q
}

func (s *Server) topsCategories(periodo string, since int64) ([]CommunityRank, error) {
	var out []CommunityRank
	err := s.topsCategoriesQuery(periodo, since).Scan(&out).Error
	return out, err
}

func (s *Server) topsUsers(periodo string, since int64) ([]UserWithPoints, error) {
	if periodo == "todo" {
		return s.topUsers(topsLimit)
	}
	var out []UserWithPoints
	err := s.topsUsersQuery(since).Scan(&out).Error
	return out, err
}

// topsUsersQuery calcula el karma del período: votos dentro de la ventana a
// los posts de cada autor.
func (s *Server) topsUsersQuery(since int64) *gorm.DB {
	return s.db.Model(&models.User{}).
		Select("users.*, COALESCE(SUM(votes.value), 0) AS karma").
		Joins("JOIN posts ON posts.author_id = users.id").
		Joins("JOIN votes ON votes.post_id = posts.id").
		Where("votes.created_at >= ?", since).
		Group("users.id").
		Having("SUM(votes.value) > 0").
		Order("karma DESC, users.id ASC").
		Limit(topsLimit)
}
