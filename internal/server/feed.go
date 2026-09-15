package server

import (
	"gorm.io/gorm"

	"cdc/internal/models"
)

const feedLimit = 20

func isFeedTab(tab string) bool {
	switch tab {
	case "recientes", "destacados", "populares", "activos", "siguiendo":
		return true
	}
	return false
}

// feedQuery devuelve una página de posts y el total para el pager.
func (s *Server) feedQuery(tab string, page int, uid uint) ([]models.Post, int64, error) {
	base := func() *gorm.DB {
		q := s.db.Model(&models.Post{})
		if uid != 0 {
			q = q.Where("posts.id NOT IN (SELECT post_id FROM hidden_posts WHERE user_id = ?)", uid)
		}
		switch tab {
		case "destacados", "populares":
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
	var total int64
	if err := base().Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var posts []models.Post
	if err := base().Limit(feedLimit).Offset((page - 1) * feedLimit).Find(&posts).Error; err != nil {
		return nil, 0, err
	}
	return posts, total, nil
}

func (s *Server) communityPosts(communityID uint, page int, uid uint) ([]models.Post, int64, error) {
	base := func() *gorm.DB {
		q := s.db.Model(&models.Post{}).Where("community_id = ?", communityID)
		if uid != 0 {
			q = q.Where("posts.id NOT IN (SELECT post_id FROM hidden_posts WHERE user_id = ?)", uid)
		}
		return q.Order("last_comment_at DESC, id DESC")
	}
	var total int64
	if err := base().Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var posts []models.Post
	if err := base().Limit(feedLimit).Offset((page - 1) * feedLimit).Find(&posts).Error; err != nil {
		return nil, 0, err
	}
	return posts, total, nil
}

// enrich agrega autor, karma, comunidad, contador de comentarios y mi voto.
func (s *Server) enrich(posts []models.Post, uid uint) ([]FeedPost, error) {
	out := make([]FeedPost, 0, len(posts))
	if len(posts) == 0 {
		return out, nil
	}
	authorIDs := make([]uint, 0, len(posts))
	commIDs := make([]uint, 0, len(posts))
	for _, p := range posts {
		authorIDs = append(authorIDs, p.AuthorID)
		if p.CommunityID != nil {
			commIDs = append(commIDs, *p.CommunityID)
		}
	}
	authorByID, err := s.authorsByID(authorIDs)
	if err != nil {
		return nil, err
	}
	karma, err := s.karmaByUser(authorIDs)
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
		Where("post_id IN ?", postIDs(posts)).Group("post_id").Scan(&counts).Error; err != nil {
		return nil, err
	}
	countByPost := map[uint]int64{}
	for _, c := range counts {
		countByPost[c.PostID] = c.Total
	}
	voteByPost := map[uint]int{}
	savedByPost := map[uint]bool{}
	hiddenByPost := map[uint]bool{}
	if uid != 0 {
		var votes []models.Vote
		if err := s.db.Where("user_id = ? AND post_id IN ?", uid, postIDs(posts)).Find(&votes).Error; err != nil {
			return nil, err
		}
		for _, v := range votes {
			voteByPost[v.PostID] = v.Value
		}
		var savedIDs []uint
		if err := s.db.Model(&models.SavedPost{}).
			Where("user_id = ? AND post_id IN ?", uid, postIDs(posts)).
			Pluck("post_id", &savedIDs).Error; err != nil {
			return nil, err
		}
		for _, id := range savedIDs {
			savedByPost[id] = true
		}
		var hiddenIDs []uint
		if err := s.db.Model(&models.HiddenPost{}).
			Where("user_id = ? AND post_id IN ?", uid, postIDs(posts)).
			Pluck("post_id", &hiddenIDs).Error; err != nil {
			return nil, err
		}
		for _, id := range hiddenIDs {
			hiddenByPost[id] = true
		}
	}
	for _, p := range posts {
		fp := FeedPost{
			Post: p, CommentCount: countByPost[p.ID], MyVote: voteByPost[p.ID],
			AuthorKarma: karma[p.AuthorID], Saved: savedByPost[p.ID], Hidden: hiddenByPost[p.ID],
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

func (s *Server) karmaByUser(ids []uint) (map[uint]int64, error) {
	m := make(map[uint]int64, len(ids))
	if len(ids) == 0 {
		return m, nil
	}
	var rows []struct {
		AuthorID uint
		Karma    int64
	}
	if err := s.db.Model(&models.Post{}).
		Select("author_id, COALESCE(SUM(points), 0) AS karma").
		Where("author_id IN ?", ids).
		Group("author_id").
		Scan(&rows).Error; err != nil {
		return nil, err
	}
	for _, r := range rows {
		m[r.AuthorID] = r.Karma
	}
	return m, nil
}

func (s *Server) userKarma(userID uint) (int64, error) {
	var row struct{ Karma int64 }
	if err := s.db.Model(&models.Post{}).
		Select("COALESCE(SUM(points), 0) AS karma").
		Where("author_id = ?", userID).
		Scan(&row).Error; err != nil {
		return 0, err
	}
	return row.Karma, nil
}

func (s *Server) topUsers(limit int) ([]UserWithPoints, error) {
	var out []UserWithPoints
	err := s.db.Model(&models.User{}).
		Select("users.*, COALESCE(SUM(posts.points), 0) AS karma").
		Joins("LEFT JOIN posts ON posts.author_id = users.id").
		Group("users.id").
		Order("karma DESC, users.id ASC").
		Limit(limit).
		Scan(&out).Error
	return out, err
}

func (s *Server) loadStats() (Stats, error) {
	var st Stats
	if err := s.db.Model(&models.User{}).Count(&st.Members).Error; err != nil {
		return st, err
	}
	if err := s.db.Model(&models.Post{}).Count(&st.Posts).Error; err != nil {
		return st, err
	}
	if err := s.db.Model(&models.Comment{}).Count(&st.Comments).Error; err != nil {
		return st, err
	}
	if err := s.db.Model(&models.User{}).
		Where("last_seen >= ?", models.Now()-onlineWindow).Count(&st.Online).Error; err != nil {
		return st, err
	}
	return st, nil
}

// lastReplies trae hasta limitPer respuestas recientes por post (ventana SQL).
func (s *Server) lastReplies(postIDs []uint, limitPer int) (map[uint][]CommentPreview, error) {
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
