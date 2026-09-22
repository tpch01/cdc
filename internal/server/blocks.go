package server

import (
	"net/http"

	"gorm.io/gorm"

	"cdc/internal/models"
)

// blockedBetween responde si hay un bloqueo en cualquier dirección. El bloqueo
// es de efecto mutuo (ADR-29): alcanza con una fila.
func blockedBetween(db *gorm.DB, a, b uint) (bool, error) {
	if a == 0 || b == 0 {
		return false, nil
	}
	var n int64
	err := db.Model(&models.Block{}).
		Where("(blocker_id = ? AND blocked_id = ?) OR (blocker_id = ? AND blocked_id = ?)", a, b, b, a).
		Count(&n).Error
	return n > 0, err
}

// notBlockedPosts excluye los posts de usuarios bloqueados en cualquier
// dirección.
func notBlockedPosts(q *gorm.DB, uid uint) *gorm.DB {
	if uid == 0 {
		return q
	}
	return q.
		Where("posts.author_id NOT IN (SELECT blocked_id FROM blocks WHERE blocker_id = ?)", uid).
		Where("posts.author_id NOT IN (SELECT blocker_id FROM blocks WHERE blocked_id = ?)", uid)
}

// visiblePosts excluye los posts ocultos del viewer y los de usuarios
// bloqueados en cualquier dirección.
func visiblePosts(q *gorm.DB, uid uint) *gorm.DB {
	if uid == 0 {
		return q
	}
	return notBlockedPosts(q, uid).
		Where("posts.id NOT IN (SELECT post_id FROM hidden_posts WHERE user_id = ?)", uid)
}

// visibleComments filtra los comentarios de usuarios bloqueados.
func visibleComments(q *gorm.DB, uid uint) *gorm.DB {
	if uid == 0 {
		return q
	}
	return q.
		Where("comments.author_id NOT IN (SELECT blocked_id FROM blocks WHERE blocker_id = ?)", uid).
		Where("comments.author_id NOT IN (SELECT blocker_id FROM blocks WHERE blocked_id = ?)", uid)
}

// visibleUsers filtra los usuarios bloqueados en cualquier dirección.
func visibleUsers(q *gorm.DB, uid uint) *gorm.DB {
	if uid == 0 {
		return q
	}
	return q.
		Where("users.id NOT IN (SELECT blocked_id FROM blocks WHERE blocker_id = ?)", uid).
		Where("users.id NOT IN (SELECT blocker_id FROM blocks WHERE blocked_id = ?)", uid)
}

// blockedUsers lista los usuarios que bloqueé, para desbloquearlos en /settings.
func (s *Server) blockedUsers(uid uint) ([]models.User, error) {
	var users []models.User
	err := s.db.Model(&models.User{}).
		Where("id IN (?)", s.db.Model(&models.Block{}).Select("blocked_id").Where("blocker_id = ?", uid)).
		Order("username ASC").
		Find(&users).Error
	return users, err
}

// handleUserBlock alterna el bloqueo y devuelve el botón (HTMX) o vuelve a
// /settings (formulario clásico de la lista de bloqueados). Al bloquear corta
// los follows y los avisos entre ambos; el contenido ya escrito se filtra en
// las consultas.
func (s *Server) handleUserBlock(w http.ResponseWriter, r *http.Request) {
	user := ctxUser(r)
	if user == nil {
		http.Error(w, "inicia sesión", http.StatusUnauthorized)
		return
	}
	var target models.User
	if err := s.db.Where("username = ?", r.PathValue("username")).First(&target).Error; err != nil {
		s.notFound(w, r)
		return
	}
	if target.ID == user.ID {
		http.Error(w, "no puedes bloquearte a ti mismo", http.StatusBadRequest)
		return
	}

	var blocked bool
	err := s.db.Transaction(func(tx *gorm.DB) error {
		var err error
		blocked, err = toggleRow(tx,
			"blocker_id = ? AND blocked_id = ?", []any{user.ID, target.ID},
			func() *models.Block {
				return &models.Block{BlockerID: user.ID, BlockedID: target.ID, CreatedAt: models.Now()}
			})
		if err != nil || !blocked {
			return err
		}
		if err := tx.Where(
			"(follower_id = ? AND followee_id = ?) OR (follower_id = ? AND followee_id = ?)",
			user.ID, target.ID, target.ID, user.ID,
		).Delete(&models.Follow{}).Error; err != nil {
			return err
		}
		return tx.Where(
			"(user_id = ? AND actor_id = ?) OR (user_id = ? AND actor_id = ?)",
			user.ID, target.ID, target.ID, user.ID,
		).Delete(&models.Notification{}).Error
	})
	if err != nil {
		s.serverError(w, r, err)
		return
	}

	if r.Header.Get("HX-Request") != "true" {
		http.Redirect(w, r, "/settings?tab="+settingsTabPrivacidad+"#bloqueados", http.StatusSeeOther)
		return
	}
	s.renderPartial(w, r, "block_button", blockButtonData{
		Username: target.Username,
		Me:       true,
		Blocked:  blocked,
		CSRF:     tokenOf(s.secret, user.ID),
	}, http.StatusOK)
}
