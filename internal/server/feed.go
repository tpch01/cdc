package server

import (
	"net/http"
	"slices"

	"gorm.io/gorm"

	"cdc/internal/models"
)

const feedLimit = 20

var feedTabs = []string{"recientes", "destacados", "activos", "siguiendo"}

func isFeedTab(tab string) bool {
	return slices.Contains(feedTabs, tab)
}

// feedTab resuelve el tab del feed: manda el de la URL y, sin él, el default
// del dispositivo; la preferencia "siguiendo" cae a recientes sin sesión.
func feedTab(r *http.Request, uid uint) string {
	if tab := r.URL.Query().Get("tab"); isFeedTab(tab) {
		return tab
	}
	tab := prefsOf(r).Tab
	if !isFeedTab(tab) || (tab == "siguiendo" && uid == 0) {
		return tabDefault
	}
	return tab
}

// handleFeed renderiza el feed general (feed.html) con la pestaña pedida.
func (s *Server) handleFeed(w http.ResponseWriter, r *http.Request) {
	uid := currentUserID(r)
	tab := feedTab(r, uid)
	page := parsePage(r)
	limit := limitOf(r)

	var posts []models.Post
	var total int64
	if tab == "siguiendo" && uid == 0 {
		// Un anónimo no tiene a quién seguir: la pestaña queda vacía.
		posts, total = []models.Post{}, 0
	} else {
		var err error
		posts, total, err = s.feedQuery(tab, page, uid, limit)
		if err != nil {
			s.serverError(w, r, err)
			return
		}
	}
	p := pagination(page, total, limit, "/?tab="+tab)
	if page > p.TotalPages {
		s.notFound(w, r)
		return
	}
	enriched, err := s.enrich(posts, uid)
	if err != nil {
		s.serverError(w, r, err)
		return
	}

	data := FeedData{Tab: tab, Posts: enriched, Pagination: p}
	data.Page = s.page(r, "posts")
	data.Nav = "posts"
	if err := s.siteSidebarData(r, &data.Page); err != nil {
		s.serverError(w, r, err)
		return
	}
	s.render(w, r, "feed", data, http.StatusOK)
}

// feedBase arma la consulta del feed según el tab (filtros y orden).
func (s *Server) feedBase(tab string, uid uint) *gorm.DB {
	q := s.db.Model(&models.Post{})
	if uid != 0 {
		q = q.Where("posts.id NOT IN (SELECT post_id FROM hidden_posts WHERE user_id = ?)", uid)
	}
	switch tab {
	case "destacados":
		return q.Order("points DESC, id DESC")
	case "activos":
		return q.Order("last_comment_at DESC, id DESC")
	case "siguiendo":
		return q.Joins("JOIN follows ON follows.followee_id = posts.author_id AND follows.follower_id = ?", uid).
			Order("posts.created_at DESC, posts.id DESC")
	default:
		return q.Order("created_at DESC, id DESC")
	}
}

// feedQuery devuelve una página de posts y el total para el pager.
func (s *Server) feedQuery(tab string, page int, uid uint, limit int) ([]models.Post, int64, error) {
	base := func() *gorm.DB { return s.feedBase(tab, uid) }
	return paginate[models.Post](sameQuery(base), page, limit)
}

// communityBase arma la consulta de la comunidad (orden por bump).
func (s *Server) communityBase(communityID, uid uint) *gorm.DB {
	q := s.db.Model(&models.Post{}).Where("community_id = ?", communityID)
	if uid != 0 {
		q = q.Where("posts.id NOT IN (SELECT post_id FROM hidden_posts WHERE user_id = ?)", uid)
	}
	return q.Order("last_comment_at DESC, id DESC")
}

func (s *Server) communityPosts(communityID uint, page int, uid uint, limit int) ([]models.Post, int64, error) {
	base := func() *gorm.DB { return s.communityBase(communityID, uid) }
	return paginate[models.Post](sameQuery(base), page, limit)
}

// enrich agrega autor, puntos, comunidad, contador de comentarios y mi voto.
func (s *Server) enrich(posts []models.Post, uid uint) ([]PostView, error) {
	out := make([]PostView, 0, len(posts))
	if len(posts) == 0 {
		return out, nil
	}
	authorIDs := make([]uint, 0, len(posts))
	commIDs := make([]uint, 0, len(posts))
	ids := make([]uint, 0, len(posts))
	for _, p := range posts {
		authorIDs = append(authorIDs, p.AuthorID)
		ids = append(ids, p.ID)
		if p.CommunityID != nil {
			commIDs = append(commIDs, *p.CommunityID)
		}
	}
	authorByID, err := s.authorsByID(authorIDs)
	if err != nil {
		return nil, err
	}
	points, err := s.pointsByUser(authorIDs)
	if err != nil {
		return nil, err
	}
	var comms []models.Community
	if len(commIDs) > 0 {
		if err := s.db.Where("id IN ?", commIDs).Find(&comms).Error; err != nil {
			return nil, err
		}
	}
	commByID := map[uint]models.Community{}
	for _, c := range comms {
		commByID[c.ID] = c
	}
	var counts []struct {
		PostID uint
		Total  int64
	}
	if err := s.db.Model(&models.Comment{}).Select("post_id, COUNT(*) AS total").
		Where("post_id IN ?", ids).Group("post_id").Scan(&counts).Error; err != nil {
		return nil, err
	}
	countByPost := map[uint]int64{}
	for _, c := range counts {
		countByPost[c.PostID] = c.Total
	}
	voteByPost := map[uint]int{}
	savedByPost := map[uint]bool{}
	if uid != 0 {
		var votes []models.Vote
		if err := s.db.Where("user_id = ? AND post_id IN ?", uid, ids).Find(&votes).Error; err != nil {
			return nil, err
		}
		for _, v := range votes {
			voteByPost[v.PostID] = v.Value
		}
		var savedIDs []uint
		if err := s.db.Model(&models.SavedPost{}).
			Where("user_id = ? AND post_id IN ?", uid, ids).
			Pluck("post_id", &savedIDs).Error; err != nil {
			return nil, err
		}
		for _, id := range savedIDs {
			savedByPost[id] = true
		}
	}
	for _, p := range posts {
		fp := PostView{
			Post: p, CommentCount: countByPost[p.ID], MyVote: voteByPost[p.ID],
			AuthorPoints: points[p.AuthorID], Saved: savedByPost[p.ID],
		}
		if a, ok := authorByID[p.AuthorID]; ok {
			fp.AuthorUsername = a.Username
		}
		if p.CommunityID != nil {
			if c, ok := commByID[*p.CommunityID]; ok {
				fp.CommunitySlug = c.Slug
				fp.CommunityName = c.Name
			}
		}
		out = append(out, fp)
	}
	return out, nil
}

func (s *Server) authorsByID(ids []uint) (map[uint]models.User, error) {
	m := make(map[uint]models.User, len(ids))
	if len(ids) == 0 {
		return m, nil
	}
	var authors []models.User
	if err := s.db.Where("id IN ?", ids).Find(&authors).Error; err != nil {
		return nil, err
	}
	for _, a := range authors {
		m[a.ID] = a
	}
	return m, nil
}

func (s *Server) pointsByUser(ids []uint) (map[uint]int64, error) {
	m := make(map[uint]int64, len(ids))
	if len(ids) == 0 {
		return m, nil
	}
	var rows []struct {
		AuthorID uint
		Points   int64
	}
	if err := s.db.Model(&models.Post{}).
		Select("author_id, COALESCE(SUM(points), 0) AS points").
		Where("author_id IN ?", ids).
		Group("author_id").
		Scan(&rows).Error; err != nil {
		return nil, err
	}
	for _, r := range rows {
		m[r.AuthorID] = r.Points
	}
	return m, nil
}

func (s *Server) userPoints(userID uint) (int64, error) {
	var row struct{ Points int64 }
	if err := s.db.Model(&models.Post{}).
		Select("COALESCE(SUM(points), 0) AS points").
		Where("author_id = ?", userID).
		Scan(&row).Error; err != nil {
		return 0, err
	}
	return row.Points, nil
}

func (s *Server) topUsers(limit int) ([]UserWithPoints, error) {
	var out []UserWithPoints
	err := s.db.Model(&models.User{}).
		Select("users.*, COALESCE(SUM(posts.points), 0) AS points").
		Joins("LEFT JOIN posts ON posts.author_id = users.id").
		Group("users.id").
		Order("points DESC, users.id ASC").
		Limit(limit).
		Scan(&out).Error
	return out, err
}

func (s *Server) loadStats() (Stats, error) {
	var st Stats
	err := s.db.Raw(`SELECT
		(SELECT COUNT(*) FROM users) AS members,
		(SELECT COUNT(*) FROM posts) AS posts,
		(SELECT COUNT(*) FROM comments) AS comments,
		(SELECT COUNT(*) FROM users WHERE last_seen >= ?
			AND id NOT IN (SELECT user_id FROM user_prefs WHERE hide_online)) AS online`,
		models.Now()-onlineWindow).Scan(&st).Error
	return st, err
}

// lastComments trae hasta limitPer comentarios recientes por post (ventana SQL).
func (s *Server) lastComments(postIDs []uint, limitPer int) (map[uint][]CommentPreview, error) {
	m := map[uint][]CommentPreview{}
	if len(postIDs) == 0 {
		return m, nil
	}
	var rows []struct {
		ID       uint
		PostID   uint
		AuthorID uint
		Content  string
	}
	err := s.db.Raw(`SELECT id, post_id, author_id, content FROM (
			SELECT id, post_id, author_id, content,
			       ROW_NUMBER() OVER (PARTITION BY post_id ORDER BY created_at DESC, id DESC) AS rn
			FROM comments WHERE post_id IN ?
		) WHERE rn <= ?`, postIDs, limitPer).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	authorIDs := make([]uint, 0, len(rows))
	for _, r := range rows {
		authorIDs = append(authorIDs, r.AuthorID)
	}
	authors, err := s.authorsByID(authorIDs)
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		m[r.PostID] = append(m[r.PostID], CommentPreview{
			ID: r.ID, AuthorUsername: authors[r.AuthorID].Username, Content: r.Content,
		})
	}
	return m, nil
}

func postIDs(posts []models.Post) []uint {
	ids := make([]uint, 0, len(posts))
	for _, p := range posts {
		ids = append(ids, p.ID)
	}
	return ids
}
