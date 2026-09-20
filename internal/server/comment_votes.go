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

	var view voteView
	err = s.db.Transaction(func(tx *gorm.DB) error {
		var n int64
		if e := tx.Model(&models.Comment{}).Where("id = ?", commentID).Count(&n).Error; e != nil {
			return e
		}
		if n == 0 {
			return errCommentNotFound
		}
		var delta int
		var v models.CommentVote
		e := tx.Where("comment_id = ? AND user_id = ?", commentID, user.ID).First(&v).Error
		switch {
		case errors.Is(e, gorm.ErrRecordNotFound):
			if e := tx.Create(&models.CommentVote{
				CommentID: commentID,
				UserID:    user.ID,
				Value:     value,
				CreatedAt: models.Now(),
			}).Error; e != nil {
				return e
			}
			delta, view.MyVote = value, value
		case e != nil:
			return e
		default:
			remove, d := voteDelta(v.Value, value)
			delta = d
			if remove {
				if e := tx.Delete(&v).Error; e != nil {
					return e
				}
				view.MyVote = 0
			} else {
				if e := tx.Model(&v).Update("value", value).Error; e != nil {
					return e
				}
				view.MyVote = value
			}
		}
		if e := tx.Model(&models.Comment{}).Where("id = ?", commentID).
			UpdateColumn("points", gorm.Expr("points + ?", delta)).Error; e != nil {
			return e
		}
		return tx.Raw("SELECT points FROM comments WHERE id = ?", commentID).Scan(&view.Points).Error
	})
	if errors.Is(err, errCommentNotFound) {
		s.notFound(w, r)
		return
	}
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	view.ID = commentID
	data := map[string]any{
		"Comment": view,
		"CSRF":    tokenOf(s.secret, user.ID),
		"Me":      true,
	}
	s.renderPartial(w, r, "comment_vote", data, http.StatusOK)
}
