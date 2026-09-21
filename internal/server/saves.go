package server

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"gorm.io/gorm"

	"cdc/internal/models"
)

func (s *Server) handlePostSave(w http.ResponseWriter, r *http.Request) {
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

	saved, err := togglePostTx(s.db, postID,
		"user_id = ? AND post_id = ?", []any{user.ID, postID},
		func() *models.SavedPost {
			return &models.SavedPost{UserID: user.ID, PostID: postID, CreatedAt: models.Now()}
		})
	if errors.Is(err, errPostNotFound) {
		s.notFound(w, r)
		return
	}
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	if target := r.Header.Get("HX-Target"); isRowTarget(target) {
		w.WriteHeader(http.StatusOK)
		return
	}
	data := saveButtonData{PostID: postID, Saved: saved}
	s.renderPartial(w, r, "save_button", data, http.StatusOK)
}

func (s *Server) handlePostHide(w http.ResponseWriter, r *http.Request) {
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

	hidden, err := togglePostTx(s.db, postID,
		"user_id = ? AND post_id = ?", []any{user.ID, postID},
		func() *models.HiddenPost {
			return &models.HiddenPost{UserID: user.ID, PostID: postID, CreatedAt: models.Now()}
		})
	if errors.Is(err, errPostNotFound) {
		s.notFound(w, r)
		return
	}
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	// Si el target es la fila completa (thread-N en boards) htmx la elimina
	// con outerHTML: el server responde vacío en vez del botón.
	if target := r.Header.Get("HX-Target"); isRowTarget(target) {
		w.WriteHeader(http.StatusOK)
		return
	}
	data := hideButtonData{PostID: postID, Hidden: hidden}
	s.renderPartial(w, r, "hide_button", data, http.StatusOK)
}

// togglePostTx valida que el post exista y hace el toggle de la fila
// (guardado u oculto) en una transacción; devuelve true si quedó creada.
func togglePostTx[T any](gdb *gorm.DB, postID uint, where string, args []any, build func() *T) (bool, error) {
	var on bool
	err := gdb.Transaction(func(tx *gorm.DB) error {
		var n int64
		if e := tx.Model(&models.Post{}).Where("id = ?", postID).Count(&n).Error; e != nil {
			return e
		}
		if n == 0 {
			return errPostNotFound
		}
		var e error
		on, e = toggleRow(tx, where, args, build)
		return e
	})
	return on, err
}

// isRowTarget indica si el swap de htmx apunta a una fila completa que debe
// desaparecer (post-N en feeds, perfil y pestañas, thread-N en boards).
func isRowTarget(target string) bool {
	return strings.HasPrefix(target, "post-") || strings.HasPrefix(target, "thread-")
}

// hiddenForUser resuelve si el post está oculto para el usuario. Solo lo
// consulta el detalle (para el botón mostrar/ocultar): los listados filtran
// los ocultos o resuelven la etiqueta por contexto, sin leer el estado.
func (s *Server) hiddenForUser(userID, postID uint) (bool, error) {
	var n int64
	err := s.db.Model(&models.HiddenPost{}).
		Where("user_id = ? AND post_id = ?", userID, postID).
		Count(&n).Error
	return n > 0, err
}
