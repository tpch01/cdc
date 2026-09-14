package server

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"gorm.io/gorm"

	"cdc/internal/models"
)

func (s *Server) handleSave(w http.ResponseWriter, r *http.Request) {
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
	postID := uint(id)

	var saved bool
	err = s.db.Transaction(func(tx *gorm.DB) error {
		var n int64
		if e := tx.Model(&models.Post{}).Where("id = ?", postID).Count(&n).Error; e != nil {
			return e
		}
		if n == 0 {
			return errPostNotFound
		}
		var e error
		saved, e = toggleRow(tx, "user_id = ? AND post_id = ?", []any{user.ID, postID},
			func() *models.SavedPost {
				return &models.SavedPost{UserID: user.ID, PostID: postID, CreatedAt: models.Now()}
			})
		return e
	})
	if errors.Is(err, errPostNotFound) {
		s.notFound(w, r)
		return
	}
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	if strings.HasPrefix(r.Header.Get("HX-Target"), "post-") {
		w.WriteHeader(http.StatusOK)
		return
	}
	data := map[string]any{"PostID": postID, "Saved": saved, "CSRF": tokenOf(s.secret, user.ID)}
	s.renderPartial(w, r, "save_button", data, http.StatusOK)
}

func (s *Server) handleHide(w http.ResponseWriter, r *http.Request) {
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
	postID := uint(id)

	var hidden bool
	err = s.db.Transaction(func(tx *gorm.DB) error {
		var n int64
		if e := tx.Model(&models.Post{}).Where("id = ?", postID).Count(&n).Error; e != nil {
			return e
		}
		if n == 0 {
			return errPostNotFound
		}
		var e error
		hidden, e = toggleRow(tx, "user_id = ? AND post_id = ?", []any{user.ID, postID},
			func() *models.HiddenPost {
				return &models.HiddenPost{UserID: user.ID, PostID: postID, CreatedAt: models.Now()}
			})
		return e
	})
	if errors.Is(err, errPostNotFound) {
		s.notFound(w, r)
		return
	}
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	if strings.HasPrefix(r.Header.Get("HX-Target"), "post-") {
		w.WriteHeader(http.StatusOK)
		return
	}
	data := map[string]any{"PostID": postID, "Hidden": hidden, "CSRF": tokenOf(s.secret, user.ID)}
	s.renderPartial(w, r, "hide_button", data, http.StatusOK)
}
