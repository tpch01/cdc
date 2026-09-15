package server

import (
	"errors"
	"net/http"
	"strconv"

	"gorm.io/gorm"

	"cdc/internal/models"
)

var errPostNotFound = errors.New("post no encontrado")

// voteDelta decide qué hacer con un voto existente:
// remove borra la fila, delta ajusta los puntos acumulados.
func voteDelta(existing int, found bool, value int) (remove bool, delta int) {
	if !found {
		return false, value
	}
	if existing == value {
		return true, -value
	}
	return false, 2 * value
}

func (s *Server) handleVote(w http.ResponseWriter, r *http.Request) {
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
	postID := uint(id)

	err = s.db.Transaction(func(tx *gorm.DB) error {
		var n int64
		if e := tx.Model(&models.Post{}).Where("id = ?", postID).Count(&n).Error; e != nil {
			return e
		}
		if n == 0 {
			return errPostNotFound
		}
		var v models.Vote
		err := tx.Where("post_id = ? AND user_id = ?", postID, user.ID).First(&v).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			if e := tx.Create(&models.Vote{
				PostID:    postID,
				UserID:    user.ID,
				Value:     value,
				CreatedAt: models.Now(),
			}).Error; e != nil {
				return e
			}
			return tx.Model(&models.Post{}).Where("id = ?", postID).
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
		return tx.Model(&models.Post{}).Where("id = ?", postID).
			UpdateColumn("points", gorm.Expr("points + ?", delta)).Error
	})
	if errors.Is(err, errPostNotFound) {
		s.notFound(w, r)
		return
	}
	if err != nil {
		s.serverError(w, r, err)
		return
	}

	var post models.Post
	if err := s.db.First(&post, postID).Error; err != nil {
		s.notFound(w, r)
		return
	}
	enriched, err := s.enrich([]models.Post{post}, user.ID)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	data := map[string]any{
		"Post": enriched[0],
		"CSRF": tokenOf(s.secret, user.ID),
		"Me":   true,
	}
	s.renderPartial(w, r, "vote", data, http.StatusOK)
}
