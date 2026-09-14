package server

import (
	"net/http"

	"cdc/internal/models"
)

func (s *Server) handleCommunities(w http.ResponseWriter, r *http.Request) {
	uid := currentUserID(r)
	var communities []models.Community
	if err := s.db.Order("name ASC").Find(&communities).Error; err != nil {
		s.serverError(w, r, err)
		return
	}
	postCounts, err := s.countByCommunity(&models.Post{})
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	memberCounts, err := s.countByCommunity(&models.CommunityFollow{})
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	following := map[uint]bool{}
	if uid != 0 {
		var cfs []models.CommunityFollow
		if err := s.db.Where("user_id = ?", uid).Find(&cfs).Error; err != nil {
			s.serverError(w, r, err)
			return
		}
		for _, cf := range cfs {
			following[cf.CommunityID] = true
		}
	}
	views := make([]CommunityView, 0, len(communities))
	for _, c := range communities {
		views = append(views, CommunityView{
			Community: c,
			Posts:     postCounts[c.ID],
			Members:   memberCounts[c.ID],
			Following: following[c.ID],
		})
	}
	data := CommunitiesData{Page: s.page(r, "comunidades"), Communities: views}
	data.Nav = "comunidades"
	s.render(w, r, "communities", data, http.StatusOK)
}

func (s *Server) countByCommunity(model any) (map[uint]int64, error) {
	var rows []struct {
		CommunityID uint
		Total       int64
	}
	if err := s.db.Model(model).
		Select("community_id, COUNT(*) AS total").
		Where("community_id IS NOT NULL").
		Group("community_id").
		Scan(&rows).Error; err != nil {
		return nil, err
	}
	m := make(map[uint]int64, len(rows))
	for _, r := range rows {
		m[r.CommunityID] = r.Total
	}
	return m, nil
}
