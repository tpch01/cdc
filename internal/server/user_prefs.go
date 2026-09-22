package server

import (
	"errors"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"cdc/internal/models"
)

// defaultUserPrefs son los valores que rigen cuando el usuario todavía no
// guardó preferencias: todo avisado, todos pueden escribirle, perfil indexable
// y presencia visible.
func defaultUserPrefs(uid uint) models.UserPrefs {
	return models.UserPrefs{
		UserID:            uid,
		NotifyPostVote:    true,
		NotifyCommentVote: true,
		NotifyComment:     true,
		NotifyReply:       true,
		NotifyFollow:      true,
		WhoCanMessage:     models.MsgTodos,
	}
}

// userPrefs lee las preferencias del usuario; sin fila (o sin sesión) devuelve
// los defaults.
func userPrefs(db *gorm.DB, uid uint) (models.UserPrefs, error) {
	p := defaultUserPrefs(uid)
	if uid == 0 {
		return p, nil
	}
	var row models.UserPrefs
	err := db.First(&row, uid).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return p, nil
	}
	if err != nil {
		return p, err
	}
	return row, nil
}

// saveUserPrefs guarda la fila completa (upsert): la primera vez la crea.
func saveUserPrefs(db *gorm.DB, p *models.UserPrefs) error {
	return db.Clauses(clause.OnConflict{UpdateAll: true}).Create(p).Error
}

// canMessageTo aplica la política del destinatario: "seguidos" exige que el
// destinatario siga al remitente.
func (s *Server) canMessageTo(targetID, senderID uint) (bool, string, error) {
	prefs, err := userPrefs(s.db, targetID)
	if err != nil {
		return false, "", err
	}
	switch prefs.WhoCanMessage {
	case models.MsgNadie:
		return false, "no acepta mensajes privados", nil
	case models.MsgSeguidos:
		var n int64
		if err := s.db.Model(&models.Follow{}).
			Where("follower_id = ? AND followee_id = ?", targetID, senderID).
			Count(&n).Error; err != nil {
			return false, "", err
		}
		if n == 0 {
			return false, "solo acepta mensajes de a quienes sigue", nil
		}
	}
	return true, "", nil
}

// noindexUserIDs son los usuarios que pidieron no aparecer en el sitemap.
func (s *Server) noindexUserIDs() ([]uint, error) {
	var ids []uint
	err := s.db.Model(&models.UserPrefs{}).Where("profile_noindex").Pluck("user_id", &ids).Error
	return ids, err
}
