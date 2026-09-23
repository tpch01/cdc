package server

import (
	"net/http"
	"strings"
	"unicode/utf8"

	"gorm.io/gorm"

	"cdc/internal/models"
)

const (
	communityNameMin = 3
	communityNameMax = 60
	communityDescMax = 200
)

// Vistas de /comunidades: la grilla ordenada de tres formas. "directorio" y
// "actividad" fueron las vistas anteriores y siguen resolviendo a "todos".
const (
	communitiesTabTodos        = "todos"
	communitiesTabPopular      = "popular"
	communitiesTabRecomendadas = "recomendadas"
)

func isCommunitiesTab(tab string) bool {
	return tab == communitiesTabTodos || tab == communitiesTabPopular || tab == communitiesTabRecomendadas
}

func (s *Server) handleCommunities(w http.ResponseWriter, r *http.Request) {
	s.renderCommunities(w, r, CommunitiesData{}, http.StatusOK)
}

func (s *Server) renderCommunities(w http.ResponseWriter, r *http.Request, data CommunitiesData, status int) {
	uid := currentUserID(r)
	tab := r.URL.Query().Get("tab")
	if !isCommunitiesTab(tab) {
		tab = communitiesTabTodos
	}

	page := parsePage(r)
	limit := limitOf(r)
	communities, total, err := s.communitiesPage(tab, page, limit)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	p := pagination(page, total, limit, "/comunidades?tab="+tab)
	if page > p.TotalPages {
		s.notFound(w, r)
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
	visits, err := s.communityWeeklyVisits()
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

	data.Tab = tab
	data.Total = total
	data.Communities = withVisits(communityViews(communities, postCounts, memberCounts, following), visits)
	data.Pagination = p
	data.Page = s.page(r, "comunidades")
	data.Nav = "comunidades"
	if err := s.siteSidebarData(r, &data.Page); err != nil {
		s.serverError(w, r, err)
		return
	}
	s.render(w, r, "communities", data, status)
}

func (s *Server) handleCommunityCreate(w http.ResponseWriter, r *http.Request) {
	user := ctxUser(r)
	if user == nil {
		http.Error(w, "inicia sesión", http.StatusUnauthorized)
		return
	}
	name := strings.TrimSpace(r.FormValue("name"))
	desc := strings.TrimSpace(r.FormValue("description"))
	data := CommunitiesData{FormName: name, FormDesc: desc}
	data.FormErr = validateCommunity(name, desc)
	if data.FormErr == "" && slugify(name) == "" {
		data.FormErr = "el nombre necesita letras o números"
	}
	if data.FormErr != "" {
		s.renderCommunities(w, r, data, http.StatusUnprocessableEntity)
		return
	}

	var com models.Community
	err := s.db.Transaction(func(tx *gorm.DB) error {
		slug, err := uniqueSlug(tx, slugify(name))
		if err != nil {
			return err
		}
		com = models.Community{Slug: slug, Name: name, Description: desc, CreatedAt: models.Now()}
		return tx.Create(&com).Error
	})
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	http.Redirect(w, r, "/c/"+com.Slug, http.StatusSeeOther)
}

func validateCommunity(name, desc string) string {
	switch {
	case utf8.RuneCountInString(name) < communityNameMin:
		return "el nombre necesita al menos 3 caracteres"
	case utf8.RuneCountInString(name) > communityNameMax:
		return "el nombre supera los 60 caracteres"
	case utf8.RuneCountInString(desc) > communityDescMax:
		return "la descripción supera los 200 caracteres"
	}
	return ""
}

func communityViews(cs []models.Community, postCounts, memberCounts map[uint]int64, following map[uint]bool) []CommunityView {
	views := make([]CommunityView, 0, len(cs))
	for _, c := range cs {
		views = append(views, CommunityView{
			Community: c,
			Posts:     postCounts[c.ID],
			Members:   memberCounts[c.ID],
			Following: following[c.ID],
		})
	}
	return views
}

// withVisits completa cada tarjeta con las visitas de la última semana.
func withVisits(views []CommunityView, visits map[uint]int64) []CommunityView {
	for i := range views {
		views[i].WeeklyVisits = visits[views[i].ID]
	}
	return views
}

// communitiesPage devuelve una página de la tab pedida con su total: todos y
// popular cuentan todas las comunidades, recomendadas solo las que tienen
// posts (el JOIN de la query).
func (s *Server) communitiesPage(tab string, page, limit int) ([]models.Community, int64, error) {
	offset := (page - 1) * limit
	switch tab {
	case communitiesTabPopular:
		var total int64
		if err := s.db.Model(&models.Community{}).Count(&total).Error; err != nil {
			return nil, 0, err
		}
		var out []models.Community
		err := s.communitiesByWeeklyVisitsQuery().
			Limit(limit).Offset(offset).Scan(&out).Error
		return out, total, err
	case communitiesTabRecomendadas:
		var total int64
		if err := s.db.Model(&models.Community{}).
			Joins("JOIN posts ON posts.community_id = communities.id").
			Distinct("communities.id").Count(&total).Error; err != nil {
			return nil, 0, err
		}
		var out []models.Community
		err := s.communitiesByActivityQuery().
			Limit(limit).Offset(offset).Scan(&out).Error
		return out, total, err
	default:
		var total int64
		if err := s.db.Model(&models.Community{}).Count(&total).Error; err != nil {
			return nil, 0, err
		}
		var out []models.Community
		err := s.db.Order("name ASC").Limit(limit).Offset(offset).Find(&out).Error
		return out, total, err
	}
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
