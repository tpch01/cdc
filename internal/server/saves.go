package server

import (
	"errors"
	"net/http"
	"net/url"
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

	saved, err := togglePostTx(s.db, user.ID, postID,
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
	// Sin HTMX el formulario clásico vuelve a la página de origen: un POST
	// normal no debe terminar mostrando un fragmento suelto.
	if r.Header.Get("HX-Request") != "true" {
		redirectBack(w, r, postURL(postID))
		return
	}
	if target := r.Header.Get("HX-Target"); isRowTarget(target) {
		w.WriteHeader(http.StatusOK)
		return
	}
	data := postSaveData{PostID: postID, Saved: saved}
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

	hidden, err := togglePostTx(s.db, user.ID, postID,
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
	// Sin HTMX el formulario clásico vuelve a la página de origen: el post
	// oculto desaparece del listado al recargar.
	if r.Header.Get("HX-Request") != "true" {
		redirectBack(w, r, postURL(postID))
		return
	}
	// Si el target es la fila completa (post-N) htmx la elimina con
	// outerHTML: el server responde vacío en vez del botón.
	if target := r.Header.Get("HX-Target"); isRowTarget(target) {
		w.WriteHeader(http.StatusOK)
		return
	}
	data := postHideData{PostID: postID, Hidden: hidden}
	s.renderPartial(w, r, "hide_button", data, http.StatusOK)
}

// redirectBack vuelve a la página de origen si el referer es del mismo host
// (sin abrir redirects externos); si no, al fallback.
func redirectBack(w http.ResponseWriter, r *http.Request, fallback string) {
	target := fallback
	if ref := r.Referer(); ref != "" {
		if u, err := url.Parse(ref); err == nil && (u.Host == "" || u.Host == r.Host) && u.Path != "" {
			target = u.RequestURI()
		}
	}
	http.Redirect(w, r, target, http.StatusSeeOther)
}

// togglePostTx valida que el post exista (y no sea de un usuario bloqueado) y
// hace el toggle de la fila (guardado u oculto) en una transacción; devuelve
// true si quedó creada.
func togglePostTx[T any](gdb *gorm.DB, viewer, postID uint, where string, args []any, build func() *T) (bool, error) {
	var on bool
	err := gdb.Transaction(func(tx *gorm.DB) error {
		var post models.Post
		if e := tx.Select("id", "author_id").Where("id = ?", postID).First(&post).Error; e != nil {
			if errors.Is(e, gorm.ErrRecordNotFound) {
				return errPostNotFound
			}
			return e
		}
		blocked, e := blockedBetween(tx, viewer, post.AuthorID)
		if e != nil {
			return e
		}
		if blocked {
			return errPostNotFound
		}
		on, e = toggleRow(tx, where, args, build)
		return e
	})
	return on, err
}

// isRowTarget indica si el swap de htmx apunta a una fila completa que debe
// desaparecer (post-N en feeds, boards, perfil y pestañas).
func isRowTarget(target string) bool {
	return strings.HasPrefix(target, "post-")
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
