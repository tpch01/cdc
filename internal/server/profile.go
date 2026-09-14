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

	tab := r.URL.Query().Get("tab")
	if tab == "" {
		tab = "overview"
	}
	if !isProfileTab(tab) || (isPrivateProfileTab(tab) && !isSelf) {
		s.notFound(w, r)
		return
	}
	page := parsePage(r)

	data := ProfileData{Page: s.page(r, "@"+u.Username), Profile: &u, ActiveTab: tab, IsSelf: isSelf}
	if u.Bio != "" {
		data.Description = u.Bio
	}
	karma, err := s.userKarma(u.ID)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	data.Karma = karma
	if err := s.db.Model(&models.Post{}).Where("author_id = ?", u.ID).Count(&data.Stats.Posts).Error; err != nil {
		s.serverError(w, r, err)
		return
	}
	if err := s.db.Model(&models.Comment{}).Where("author_id = ?", u.ID).Count(&data.Stats.Comments).Error; err != nil {
		s.serverError(w, r, err)
		return
	}
	if err := s.db.Model(&models.Follow{}).Where("followee_id = ?", u.ID).Count(&data.Stats.Followers).Error; err != nil {
		s.serverError(w, r, err)
		return
	}
	if err := s.db.Model(&models.Follow{}).Where("follower_id = ?", u.ID).Count(&data.Stats.Following).Error; err != nil {
		s.serverError(w, r, err)
		return
	}
	if me != nil && !isSelf {
		var n int64
		s.db.Model(&models.Follow{}).
			Where("follower_id = ? AND followee_id = ?", me.ID, u.ID).Count(&n)
		data.Following = n > 0
	}
	for _, t := range profileTabDefs {
		if isPrivateProfileTab(t.Key) && !isSelf {
			continue
		}
		data.Tabs = append(data.Tabs, ProfileTab{
			Key: t.Key, Label: t.Label,
			URL:    "/u/" + u.Username + "?tab=" + t.Key,
			Active: t.Key == tab,
		})
	}

	switch tab {
	case "overview":
		posts, _, err := s.profilePosts(u.ID, 1, profileOverviewLimit, uid)
		if err != nil {
			s.serverError(w, r, err)
			return
		}
		comments, _, err := s.profileComments(u.ID, 1, profileOverviewLimit)
		if err != nil {
			s.serverError(w, r, err)
			return
		}
		data.Posts, data.Comments = posts, comments
	case "submitted":
		posts, total, err := s.profilePosts(u.ID, page, feedLimit, uid)
		if err != nil {
			s.serverError(w, r, err)
			return
		}
		data.Posts = posts
		data.Pagination = pagination(page, total, "/u/"+u.Username+"?tab=submitted")
		if page > data.Pagination.TotalPages {
			s.notFound(w, r)
			return
		}
	case "comments":
		comments, total, err := s.profileComments(u.ID, page, feedLimit)
		if err != nil {
			s.serverError(w, r, err)
			return
		}
		data.Comments = comments
		data.Pagination = pagination(page, total, "/u/"+u.Username+"?tab=comments")
		if page > data.Pagination.TotalPages {
			s.notFound(w, r)
			return
		}
	case "upvoted", "downvoted":
		value := 1
		if tab == "downvoted" {
			value = -1
		}
		posts, total, err := s.profileJoined(
			"JOIN votes ON votes.post_id = posts.id AND votes.user_id = ? AND votes.value = ?",
			[]any{u.ID, value}, "votes.created_at DESC, posts.id DESC", page, uid)
		if err != nil {
			s.serverError(w, r, err)
			return
		}
		data.Posts = posts
		data.Pagination = pagination(page, total, "/u/"+u.Username+"?tab="+tab)
		if page > data.Pagination.TotalPages {
			s.notFound(w, r)
			return
		}
	case "hidden":
		posts, total, err := s.profileJoined(
			"JOIN hidden_posts ON hidden_posts.post_id = posts.id AND hidden_posts.user_id = ?",
			[]any{u.ID}, "hidden_posts.created_at DESC, posts.id DESC", page, uid)
		if err != nil {
			s.serverError(w, r, err)
			return
		}
		data.Posts = posts
		data.Pagination = pagination(page, total, "/u/"+u.Username+"?tab=hidden")
		if page > data.Pagination.TotalPages {
			s.notFound(w, r)
			return
		}
	case "saved":
		posts, total, err := s.profileJoined(
			"JOIN saved_posts ON saved_posts.post_id = posts.id AND saved_posts.user_id = ?",
			[]any{u.ID}, "saved_posts.created_at DESC, posts.id DESC", page, uid)
		if err != nil {
			s.serverError(w, r, err)
			return
		}
		data.Posts = posts
		data.Pagination = pagination(page, total, "/u/"+u.Username+"?tab=saved")
		if page > data.Pagination.TotalPages {
			s.notFound(w, r)
			return
		}
	}
	s.render(w, r, "profile", data, http.StatusOK)
}

func (s *Server) profilePosts(authorID uint, page, limit int, viewer uint) ([]FeedPost, int64, error) {
	base := func() *gorm.DB {
		return s.db.Model(&models.Post{}).
			Where("author_id = ?", authorID).
			Order("created_at DESC, id DESC")
	}
	var total int64
	if err := base().Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var posts []models.Post
	if err := base().Limit(limit).Offset((page - 1) * limit).Find(&posts).Error; err != nil {
		return nil, 0, err
	}
	enriched, err := s.enrich(posts, viewer)
	if err != nil {
		return nil, 0, err
	}
	return enriched, total, nil
}

func (s *Server) profileComments(authorID uint, page, limit int) ([]ProfileComment, int64, error) {
	var total int64
	if err := s.db.Model(&models.Comment{}).Where("author_id = ?", authorID).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var comments []ProfileComment
	err := s.db.Model(&models.Comment{}).
		Select("comments.id, comments.post_id, comments.content, comments.points, comments.created_at, "+
			"posts.title AS post_title, posts.kind AS post_kind, posts.content AS post_content, "+
			"communities.slug AS community_slug, communities.name AS community_name").
		Joins("JOIN posts ON posts.id = comments.post_id").
		Joins("LEFT JOIN communities ON communities.id = posts.community_id").
		Where("comments.author_id = ?", authorID).
		Order("comments.created_at DESC, comments.id DESC").
		Limit(limit).Offset((page - 1) * limit).
		Scan(&comments).Error
	if err != nil {
		return nil, 0, err
	}
	return comments, total, nil
}

func (s *Server) profileJoined(join string, args []any, order string, page int, viewer uint) ([]FeedPost, int64, error) {
	var total int64
	if err := s.db.Model(&models.Post{}).Joins(join, args...).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var posts []models.Post
	if err := s.db.Model(&models.Post{}).Select("posts.*").Joins(join, args...).
		Order(order).Limit(feedLimit).Offset((page - 1) * feedLimit).Find(&posts).Error; err != nil {
		return nil, 0, err
	}
	enriched, err := s.enrich(posts, viewer)
	if err != nil {
		return nil, 0, err
	}
	return enriched, total, nil
}
