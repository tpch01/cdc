package server

import (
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
// los defaults. Usa Find y no First: un usuario sin fila es lo normal y no debe
// ensuciar el log con "record not found".
func userPrefs(db *gorm.DB, uid uint) (models.UserPrefs, error) {
	p := defaultUserPrefs(uid)
	if uid == 0 {
		return p, nil
	}
	var rows []models.UserPrefs
	if err := db.Where("user_id = ?", uid).Limit(1).Find(&rows).Error; err != nil {
		return p, err
	}
	if len(rows) == 0 {
		return p, nil
	}
	return rows[0], nil
}

// prefColumnsNotifications y prefColumnsPrivacy son las columnas de cada
// sección de /settings: guardar una no debe pisar la otra si llegan juntas.
var (
	prefColumnsNotifications = []string{
		"notify_post_vote", "notify_comment_vote", "notify_comment",
		"notify_reply", "notify_follow",
	}
	prefColumnsPrivacy = []string{"who_can_message", "profile_noindex", "hide_online"}
)

// saveUserPrefs guarda solo las columnas de una sección (upsert): la primera
// vez crea la fila (con los defaults del resto, que vienen de userPrefs) y las
// siguientes actualiza nada más que esas columnas. Sin esto, guardar "avisos"
// y "privacidad" a la vez hacía read-modify-write de la fila completa y una
// sección pisaba a la otra.
func saveUserPrefs(db *gorm.DB, p *models.UserPrefs, columns []string) error {
	onConflict := clause.OnConflict{
		Columns:   []clause.Column{{Name: "user_id"}},
		DoUpdates: clause.AssignmentColumns(columns),
	}
	return db.Clauses(onConflict).Create(p).Error
}

// canMessageTo aplica la política del destinatario: un bloqueo en cualquier
// dirección corta los mensajes; "seguidos" exige que el destinatario siga al
// remitente.
func (s *Server) canMessageTo(targetID, senderID uint) (bool, string, error) {
	if blocked, err := blockedBetween(s.db, targetID, senderID); err != nil {
		return false, "", err
	} else if blocked {
		return false, "no acepta mensajes privados", nil
	}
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
