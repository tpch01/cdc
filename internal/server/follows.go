package server

import (
	"errors"
	"net/http"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"cdc/internal/models"
)

func (s *Server) handleUserFollow(w http.ResponseWriter, r *http.Request) {
	user := ctxUser(r)
	if user == nil {
		http.Error(w, "inicia sesión", http.StatusUnauthorized)
		return
	}
	username := r.PathValue("username")
	var target models.User
	if err := s.db.Where("username = ?", username).First(&target).Error; err != nil {
		s.notFound(w, r)
		return
	}
	if target.ID == user.ID {
		http.Error(w, "no puedes seguirte a ti mismo", http.StatusBadRequest)
		return
	}
	if blocked, err := blockedBetween(s.db, user.ID, target.ID); err != nil {
		s.serverError(w, r, err)
		return
	} else if blocked {
		http.Error(w, "no puedes seguir a este usuario", http.StatusForbidden)
		return
	}

	var following bool
	err := s.db.Transaction(func(tx *gorm.DB) error {
		var err error
		following, err = toggleRow(tx,
			"follower_id = ? AND followee_id = ?", []any{user.ID, target.ID},
			func() *models.Follow {
				return &models.Follow{FollowerID: user.ID, FolloweeID: target.ID, CreatedAt: models.Now()}
			})
		if err != nil || !following {
			return err
		}
		return notify(tx, target.ID, user.ID, models.NotifyFollow, nil, nil)
	})
	if err != nil {
		s.serverError(w, r, err)
		return
	}

	data := followButtonData{
		Username:  target.Username,
		Me:        true,
		Following: following,
		CSRF:      tokenOf(s.secret, user.ID),
	}
	s.renderPartial(w, r, "follow_button", data, http.StatusOK)
}

// toggleRow crea la fila si no existe y la borra si existe; devuelve true si quedó creada.
func toggleRow[T any](tx *gorm.DB, where string, args []any, build func() *T) (bool, error) {
	var row T
	err := tx.Where(where, args...).First(&row).Error
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		// OnConflict evita el 500 si dos requests crean la fila a la vez.
		return true, tx.Clauses(clause.OnConflict{DoNothing: true}).Create(build()).Error
	case err != nil:
		return false, err
	default:
		return false, tx.Delete(&row).Error
	}
}
