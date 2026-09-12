package http

import (
	"errors"
	"net/http"

	"gorm.io/gorm"

	"cdc/internal/models"
)

func (s *Server) handleFollow(w http.ResponseWriter, r *http.Request) {
	user := ctxUser(r)
	if user == nil {
		http.Error(w, "iniciá sesión", http.StatusUnauthorized)
		return
	}
	username := r.PathValue("username")
	var target models.User
	if err := s.db.Where("username = ?", username).First(&target).Error; err != nil {
		http.NotFound(w, r)
		return
	}
	if target.ID == user.ID {
		http.Error(w, "no te podés seguir a vos mismo", http.StatusBadRequest)
		return
	}

	following := true
	err := s.db.Transaction(func(tx *gorm.DB) error {
		var f models.Follow
		err := tx.Where("follower_id = ? AND followee_id = ?", user.ID, target.ID).First(&f).Error
		switch {
		case errors.Is(err, gorm.ErrRecordNotFound):
			return tx.Create(&models.Follow{FollowerID: user.ID, FolloweeID: target.ID, CreatedAt: models.Now()}).Error
		case err != nil:
			return err
		default:
			following = false
			return tx.Delete(&f).Error
		}
	})
	if err != nil {
		http.Error(w, "error interno", http.StatusInternalServerError)
		return
	}

	data := map[string]any{
		"Username":  target.Username,
		"Me":        true,
		"IsSelf":    false,
		"Following": following,
	}
	s.renderPartial(w, r, "follow_button", data, http.StatusOK)
}