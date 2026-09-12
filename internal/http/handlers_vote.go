package http

import (
	"errors"
	"net/http"
	"strconv"

	"gorm.io/gorm"

	"cdc/internal/models"
)

func (s *Server) handleVote(w http.ResponseWriter, r *http.Request) {
	user := ctxUser(r)
	if user == nil {
		http.Error(w, "iniciá sesión", http.StatusUnauthorized)
		return
	}
	id, err := strconv.ParseUint(r.PathValue("id"), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	var value int
	switch r.URL.Query().Get("dir") {
	case "up":
		value = 1
	case "down":
		value = -1
	default:
		http.Error(w, "dirección inválida", http.StatusBadRequest)
		return
	}
	postID := uint(id)

	err = s.db.Transaction(func(tx *gorm.DB) error {
		var v models.Vote
		err := tx.Where("post_id = ? AND user_id = ?", postID, user.ID).First(&v).Error
		switch {
		case errors.Is(err, gorm.ErrRecordNotFound):
			if e := tx.Create(&models.Vote{PostID: postID, UserID: user.ID, Value: value, CreatedAt: models.Now()}).Error; e != nil {
				return e
			}
			return tx.Model(&models.Post{}).Where("id = ?", postID).
				UpdateColumn("points", gorm.Expr("points + ?", value)).Error
		case err != nil:
			return err
		case v.Value == value:
			if e := tx.Delete(&v).Error; e != nil {
				return e
			}
			return tx.Model(&models.Post{}).Where("id = ?", postID).
				UpdateColumn("points", gorm.Expr("points - ?", value)).Error
		default:
			if e := tx.Model(&v).Update("value", value).Error; e != nil {
				return e
			}
			return tx.Model(&models.Post{}).Where("id = ?", postID).
				UpdateColumn("points", gorm.Expr("points + ?", 2*value)).Error
		}
	})
	if err != nil {
		http.Error(w, "error interno", http.StatusInternalServerError)
		return
	}

	var post models.Post
	if err := s.db.First(&post, postID).Error; err != nil {
		http.NotFound(w, r)
		return
	}
	fp := s.enrich([]models.Post{post}, user.ID)[0]
	data := map[string]any{
		"Post": fp,
		"CSRF": tokenOf(s.secret, user.ID),
		"Me":   true,
	}
	s.renderPartial(w, r, "vote", data, http.StatusOK)
}