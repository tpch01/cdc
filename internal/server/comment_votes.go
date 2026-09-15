package server

import (
	"errors"
	"net/http"
	"strconv"

	"gorm.io/gorm"

	"cdc/internal/models"
)

var errCommentNotFound = errors.New("comentario no encontrado")

func (s *Server) handleCommentVote(w http.ResponseWriter, r *http.Request) {
	user := ctxUser(r)
	if user == nil {
		http.Error(w, "inicia sesión", http.StatusUnauthorized)
		return
	}
	id, err := strconv.ParseUint(r.PathValue("id"), 10, 64)
	if err != nil {
		s.notFound(w, r)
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
	commentID := uint(id)

	err = s.db.Transaction(func(tx *gorm.DB) error {
		var n int64
		if e := tx.Model(&models.Comment{}).Where("id = ?", commentID).Count(&n).Error; e != nil {
			return e
		}
		if n == 0 {
			return errCommentNotFound
		}
		var v models.CommentVote
		err := tx.Where("comment_id = ? AND user_id = ?", commentID, user.ID).First(&v).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			if e := tx.Create(&models.CommentVote{
				CommentID: commentID,
				UserID:    user.ID,
				Value:     value,
				CreatedAt: models.Now(),
			}).Error; e != nil {
				return e
			}
			return tx.Model(&models.Comment{}).Where("id = ?", commentID).
				UpdateColumn("points", gorm.Expr("points + ?", value)).Error
		}
		if err != nil {
			return err
		}
		remove, delta := voteDelta(v.Value, true, value)
		if remove {
			if e := tx.Delete(&v).Error; e != nil {
				return e
			}
		} else {
			if e := tx.Model(&v).Update("value", value).Error; e != nil {
				return e
			}
		}
		return tx.Model(&models.Comment{}).Where("id = ?", commentID).
			UpdateColumn("points", gorm.Expr("points + ?", delta)).Error
	})
	if errors.Is(err, errCommentNotFound) {
		s.notFound(w, r)
		return
	}
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	view, err := s.commentView(commentID, user.ID)
	if err != nil {
		s.notFound(w, r)
		return
	}
	data := map[string]any{
		"Comment": view,
		"CSRF":    tokenOf(s.secret, user.ID),
		"Me":      true,
	}
	s.renderPartial(w, r, "comment_vote", data, http.StatusOK)
}
