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
	var (
		authorID uint
		postID   uint
	)
	err = s.db.Transaction(func(tx *gorm.DB) error {
		var cm models.Comment
		if e := tx.Select("id, author_id, post_id").Where("id = ?", commentID).First(&cm).Error; e != nil {
			if errors.Is(e, gorm.ErrRecordNotFound) {
				return errCommentNotFound
			}
			return e
		}
		authorID, postID = cm.AuthorID, cm.PostID
		if blocked, e := blockedBetween(tx, user.ID, authorID); e != nil {
			return e
		} else if blocked {
			return errCommentNotFound
		}
		remove, delta, e := toggleVote[models.CommentVote](tx,
			"comment_id = ? AND user_id = ?", []any{commentID, user.ID},
			func() *models.CommentVote {
				return &models.CommentVote{CommentID: commentID, UserID: user.ID, Value: value, CreatedAt: models.Now()}
			},
			func(v *models.CommentVote) int { return v.Value },
			value)
		if e != nil {
			return e
		}
		view.MyVote = value
		if remove {
			view.MyVote = 0
		}
		if !remove && value == 1 {
			if e := notifyVoteOnce(tx, authorID, user.ID, models.NotifyCommentVote, &postID, &commentID); e != nil {
				return e
			}
		} else if e := clearVoteNotification(tx, authorID, user.ID, models.NotifyCommentVote, &postID, &commentID); e != nil {
			return e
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
	data := commentVoteData{
		Comment: view,
		CSRF:    tokenOf(s.secret, user.ID),
		Me:      true,
	}
	s.renderPartial(w, r, "comment_vote", data, http.StatusOK)
}
