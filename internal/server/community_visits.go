package server

import (
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"cdc/internal/models"
)

// visitDayLayout es el día local del servidor como clave del contador.
const visitDayLayout = "2006-01-02"

// registerCommunityVisit suma una visita del día a la comunidad. Es un
// contador agregado (nunca guarda quién visitó): un UPSERT por vista de
// /c/{slug}.
func (s *Server) registerCommunityVisit(communityID uint) error {
	v := models.CommunityVisit{
		CommunityID: communityID,
		Day:         time.Now().Format(visitDayLayout),
		Visits:      1,
	}
	return s.db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "community_id"}, {Name: "day"}},
		DoUpdates: clause.Assignments(map[string]any{"visits": gorm.Expr("visits + 1")}),
	}).Create(&v).Error
}

// communityWeeklyVisits suma las visitas de los últimos 7 días por comunidad.
func (s *Server) communityWeeklyVisits() (map[uint]int64, error) {
	since := time.Now().AddDate(0, 0, -7).Format(visitDayLayout)
	var rows []struct {
		CommunityID uint
		Visits      int64
	}
	if err := s.db.Model(&models.CommunityVisit{}).
		Select("community_id, SUM(visits) AS visits").
		Where("day >= ?", since).
		Group("community_id").
		Scan(&rows).Error; err != nil {
		return nil, err
	}
	out := make(map[uint]int64, len(rows))
	for _, r := range rows {
		out[r.CommunityID] = r.Visits
	}
	return out, nil
}

// communitiesByWeeklyVisits ordena por visitas de la última semana; las
// comunidades sin visitas quedan al final, por nombre.
func (s *Server) communitiesByWeeklyVisits() ([]models.Community, error) {
	since := time.Now().AddDate(0, 0, -7).Format(visitDayLayout)
	var out []models.Community
	err := s.db.Model(&models.Community{}).
		Select("communities.*, COALESCE(SUM(community_visits.visits), 0) AS weekly_visits").
		Joins("LEFT JOIN community_visits ON community_visits.community_id = communities.id AND community_visits.day >= ?", since).
		Group("communities.id").
		Order("weekly_visits DESC, communities.name ASC").
		Scan(&out).Error
	return out, err
}

// communitiesByActivity ordena por último comentario: las comunidades sin
// posts quedan afuera (es el orden de la pestaña "recomendadas").
func (s *Server) communitiesByActivity() ([]models.Community, error) {
	var out []models.Community
	err := s.communitiesByActivityQuery().Scan(&out).Error
	return out, err
}

// communitiesByActivityQuery arma el orden por último comentario; lo usa el
// test de índices.
func (s *Server) communitiesByActivityQuery() *gorm.DB {
	return s.db.Model(&models.Community{}).
		Select("communities.*, MAX(posts.last_comment_at) AS last_activity").
		Joins("JOIN posts ON posts.community_id = communities.id").
		Group("communities.id").
		Order("last_activity DESC, communities.name ASC")
}
