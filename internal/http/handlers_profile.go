package http

import (
	"net/http"

	"cdc/internal/models"
)

type ProfileData struct {
	Page
	Profile   *models.User
	Stats     struct{ Posts, Followers, Following int64 }
	Posts     []FeedPost
	IsSelf    bool
	Following bool
}

func (s *Server) handleProfile(w http.ResponseWriter, r *http.Request) {
	username := r.PathValue("username")
	var u models.User
	if err := s.db.Where("username = ?", username).First(&u).Error; err != nil {
		http.NotFound(w, r)
		return
	}
	data := ProfileData{Page: s.page(w, r, "@"+u.Username), Profile: &u}

	s.db.Model(&models.Post{}).Where("author_id = ?", u.ID).Count(&data.Stats.Posts)
	s.db.Model(&models.Follow{}).Where("followee_id = ?", u.ID).Count(&data.Stats.Followers)
	s.db.Model(&models.Follow{}).Where("follower_id = ?", u.ID).Count(&data.Stats.Following)

	var posts []models.Post
	s.db.Where("author_id = ?", u.ID).Order("created_at DESC, id DESC").Limit(20).Find(&posts)
	data.Posts = s.enrich(posts, currentUserID(r))

	me := ctxUser(r)
	if me != nil {
		data.IsSelf = me.ID == u.ID
		if !data.IsSelf {
			var n int64
			s.db.Model(&models.Follow{}).
				Where("follower_id = ? AND followee_id = ?", me.ID, u.ID).Count(&n)
			data.Following = n > 0
		}
	}
	s.render(w, r, "profile", data, http.StatusOK)
}