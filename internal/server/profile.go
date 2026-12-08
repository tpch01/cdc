package server

import (
	"net/http"

	"gorm.io/gorm"

	"cdc/internal/models"
)

var profileTabDefs = []struct{ Key, Label string }{
	{"overview", "overview"},
	{"comments", "comentarios"},
	{"submitted", "posts"},
	{"upvoted", "votados +"},
	{"downvoted", "votados −"},
	{"hidden", "ocultos"},
	{"saved", "guardados"},
}

const profileOverviewLimit = 10

func isProfileTab(key string) bool {
	for _, t := range profileTabDefs {
		if t.Key == key {
			return true
		}
	}
	return false
}

func isPrivateProfileTab(key string) bool {
	switch key {
	case "upvoted", "downvoted", "hidden", "saved":
		return true
	}
	return false
}

func (s *Server) handleProfile(w http.ResponseWriter, r *http.Request) {
	username := r.PathValue("username")
	var u models.User
	if err := s.db.Where("username = ?", username).First(&u).Error; err != nil {
		s.notFound(w, r)
		return
	}
	uid := currentUserID(r)
	me := ctxUser(r)
	isSelf := me != nil && me.ID == u.ID
	if uid != 0 && !isSelf {
		blocked, err := blockedBetween(s.db, uid, u.ID)
		if err != nil {
			s.serverError(w, r, err)
			return
		}
		if blocked {
			// Con bloqueo en cualquier dirección el perfil no existe.
			s.notFound(w, r)
			return
		}
	}

	tab := r.URL.Query().Get("tab")
	if tab == "" {
		tab = "overview"
	}
	invalidTab := !isProfileTab(tab) || (isPrivateProfileTab(tab) && !isSelf)
	if invalidTab {
		s.notFound(w, r)
		return
	}
	page := parsePage(r)
	limit := limitOf(r)

	prefs, err := userPrefs(s.db, u.ID)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	data := ProfileData{Page: s.page(r, "@"+u.Username), Profile: &u, ActiveTab: tab, IsSelf: isSelf}
	data.NoIndex = prefs.ProfileNoindex
	if u.Bio != "" {
		data.Description = u.Bio
	}
	points, stats, err := s.profileStats(u.ID)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	data.Points, data.Stats = points, stats
	if me != nil && !isSelf {
		var n int64
		if err := s.db.Model(&models.Follow{}).
			Where("follower_id = ? AND followee_id = ?", me.ID, u.ID).Count(&n).Error; err != nil {
			s.serverError(w, r, err)
			return
		}
		data.Following = n > 0
		var b int64
		if err := s.db.Model(&models.Block{}).
			Where("blocker_id = ? AND blocked_id = ?", me.ID, u.ID).Count(&b).Error; err != nil {
			s.serverError(w, r, err)
			return
		}
		data.Blocked = b > 0
	}
	for _, t := range profileTabDefs {
		if isPrivateProfileTab(t.Key) && !isSelf {
			continue
		}
		data.Tabs = append(data.Tabs, TabLink{
			Key: t.Key, Label: t.Label,
			URL:    "/u/" + u.Username + "?tab=" + t.Key,
			Active: t.Key == tab,
		})
	}

	switch tab {
	case "overview":
		if page > 1 {
			s.notFound(w, r)
			return
		}
		posts, err := s.profilePostsOverview(u.ID, profileOverviewLimit, uid)
		if err != nil {
			s.serverError(w, r, err)
			return
		}
		comments, err := queryPage[ProfileComment](
			func() *gorm.DB { return s.profileCommentsBase(u.ID, uid) }, 1, profileOverviewLimit,
		)
		if err != nil {
			s.serverError(w, r, err)
			return
		}
		data.Posts, data.Comments = posts, comments
	case "submitted":
		posts, total, err := s.profilePosts(u.ID, page, limit, uid)
		if err != nil {
			s.serverError(w, r, err)
			return
		}
		data.Posts = posts
		if !s.setPagination(w, r, &data, page, total, limit, "/u/"+u.Username+"?tab=submitted") {
			return
		}
	case "comments":
		comments, total, err := s.profileComments(u.ID, uid, page, limit)
		if err != nil {
			s.serverError(w, r, err)
			return
		}
		data.Comments = comments
		if !s.setPagination(w, r, &data, page, total, limit, "/u/"+u.Username+"?tab=comments") {
			return
		}
	case "upvoted", "downvoted":
		value := 1
		if tab == "downvoted" {
			value = -1
		}
		posts, total, err := s.profileJoined(joinedQuery{
			join:  "JOIN votes ON votes.post_id = posts.id AND votes.user_id = ? AND votes.value = ?",
			args:  []any{u.ID, value},
			order: "votes.created_at DESC, posts.id DESC",
		}, page, uid, limit)
		if err != nil {
			s.serverError(w, r, err)
			return
		}
		data.Posts = posts
		if !s.setPagination(w, r, &data, page, total, limit, "/u/"+u.Username+"?tab="+tab) {
			return
		}
	case "hidden":
		posts, total, err := s.profileJoined(joinedQuery{
			join:  "JOIN hidden_posts ON hidden_posts.post_id = posts.id AND hidden_posts.user_id = ?",
			args:  []any{u.ID},
			order: "hidden_posts.created_at DESC, posts.id DESC",
		}, page, uid, limit)
		if err != nil {
			s.serverError(w, r, err)
			return
		}
		data.Posts = posts
		if !s.setPagination(w, r, &data, page, total, limit, "/u/"+u.Username+"?tab=hidden") {
			return
		}
	case "saved":
		posts, total, err := s.profileJoined(joinedQuery{
			join:  "JOIN saved_posts ON saved_posts.post_id = posts.id AND saved_posts.user_id = ?",
			args:  []any{u.ID},
			order: "saved_posts.created_at DESC, posts.id DESC",
		}, page, uid, limit)
		if err != nil {
			s.serverError(w, r, err)
			return
		}
		data.Posts = posts
		if !s.setPagination(w, r, &data, page, total, limit, "/u/"+u.Username+"?tab=saved") {
			return
		}
	}
	if err := s.siteSidebarData(r, &data.Page); err != nil {
		s.serverError(w, r, err)
		return
	}
	s.render(w, r, "profile", data, http.StatusOK)
}

// setPagination arma la paginación del perfil y rechaza páginas fuera de rango.
func (s *Server) setPagination(
	w http.ResponseWriter,
	r *http.Request,
	data *ProfileData,
	page int,
	total int64,
	limit int,
	baseURL string,
) bool {
	data.Pagination = pagination(page, total, limit, baseURL)
	if page > data.Pagination.TotalPages {
		s.notFound(w, r)
		return false
	}
	return true
}

func (s *Server) profilePostsBase(authorID uint) *gorm.DB {
	return s.db.Model(&models.Post{}).
		Where("author_id = ?", authorID).
		Order("created_at DESC, id DESC")
}

func (s *Server) profilePosts(authorID uint, page, limit int, viewer uint) ([]PostView, int64, error) {
	base := func() *gorm.DB { return s.profilePostsBase(authorID) }
	posts, total, err := paginate[models.Post](sameQuery(base), page, limit)
	if err != nil {
		return nil, 0, err
	}
	enriched, err := s.enrich(posts, viewer)
	if err != nil {
		return nil, 0, err
	}
	return enriched, total, nil
}

// profilePostsOverview arma la sección de posts del overview sin COUNT.
func (s *Server) profilePostsOverview(authorID uint, limit int, viewer uint) ([]PostView, error) {
	posts, err := queryPage[models.Post](func() *gorm.DB { return s.profilePostsBase(authorID) }, 1, limit)
	if err != nil {
		return nil, err
	}
	return s.enrich(posts, viewer)
}

// profileStats carga puntos y contadores del perfil en una sola query.
func (s *Server) profileStats(userID uint) (int64, ProfileStats, error) {
	var row struct {
		Points    int64
		Posts     int64
		Comments  int64
		Followers int64
		Following int64
	}
	err := s.db.Raw(`SELECT
		COALESCE((SELECT SUM(points) FROM posts WHERE author_id = ?), 0) AS points,
		(SELECT COUNT(*) FROM posts WHERE author_id = ?) AS posts,
		(SELECT COUNT(*) FROM comments WHERE author_id = ?) AS comments,
		(SELECT COUNT(*) FROM follows WHERE followee_id = ?) AS followers,
		(SELECT COUNT(*) FROM follows WHERE follower_id = ?) AS following`,
		userID, userID, userID, userID, userID).Scan(&row).Error
	if err != nil {
		return 0, ProfileStats{}, err
	}
	return row.Points, ProfileStats{
		Posts: row.Posts, Comments: row.Comments, Followers: row.Followers, Following: row.Following,
	}, nil
}

func (s *Server) profileCommentsBase(authorID, viewer uint) *gorm.DB {
	q := s.db.Model(&models.Comment{}).
		Select("comments.id, comments.post_id, comments.content, comments.points, comments.created_at, "+
			"posts.title AS post_title, posts.kind AS post_kind, posts.content AS post_content, "+
			"communities.slug AS community_slug, communities.name AS community_name").
		Joins("JOIN posts ON posts.id = comments.post_id").
		Joins("LEFT JOIN communities ON communities.id = posts.community_id").
		Where("comments.author_id = ?", authorID).
		Order("comments.created_at DESC, comments.id DESC")
	return notBlockedPosts(q, viewer)
}

func (s *Server) profileComments(authorID, viewer uint, page, limit int) ([]ProfileComment, int64, error) {
	base := func() *gorm.DB { return s.profileCommentsBase(authorID, viewer) }
	return paginate[ProfileComment](sameQuery(base), page, limit)
}

// joinedQuery describe un join de posts con una tabla auxiliar (votos,
// ocultos, guardados): el join lleva parámetros, el order fija el criterio.
type joinedQuery struct {
	join  string
	args  []any
	order string
}

func (s *Server) profileJoined(q joinedQuery, page int, viewer uint, limit int) ([]PostView, int64, error) {
	// Las pestañas del perfil (votados, ocultos, guardados) listan a propósito
	// posts ocultos: solo se filtran los bloqueados.
	countBase := func() *gorm.DB {
		return notBlockedPosts(s.db.Model(&models.Post{}).Joins(q.join, q.args...), viewer)
	}
	pageBase := func() *gorm.DB {
		return countBase().Select("posts.*").Order(q.order)
	}
	posts, total, err := paginate[models.Post](pageQuery{count: countBase, page: pageBase}, page, limit)
	if err != nil {
		return nil, 0, err
	}
	enriched, err := s.enrich(posts, viewer)
	if err != nil {
		return nil, 0, err
	}
	return enriched, total, nil
}
