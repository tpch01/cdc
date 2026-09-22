package server

import (
	"net/http"
	"sort"
	"strconv"
	"strings"

	"cdc/internal/models"
)

const (
	recentCookie = "cdc_recent"
	recentMax    = 5
)

// readRecentIDs lee los IDs de la cookie de últimos visitados (más reciente primero).
func readRecentIDs(r *http.Request) []uint {
	c, err := r.Cookie(recentCookie)
	if err != nil {
		return nil
	}
	out := make([]uint, 0, recentMax)
	seen := map[uint]bool{}
	for _, part := range strings.Split(c.Value, "-") {
		n, err := strconv.ParseUint(part, 10, 64)
		if err != nil || n == 0 || seen[uint(n)] {
			continue
		}
		seen[uint(n)] = true
		out = append(out, uint(n))
		if len(out) >= recentMax {
			break
		}
	}
	return out
}

// pushRecent agrega el post visto al frente de la cookie, sin duplicados ni overflow.
func (s *Server) pushRecent(w http.ResponseWriter, r *http.Request, postID uint) {
	ids := []uint{postID}
	for _, id := range readRecentIDs(r) {
		if id == postID {
			continue
		}
		ids = append(ids, id)
		if len(ids) >= recentMax {
			break
		}
	}
	parts := make([]string, len(ids))
	for i, id := range ids {
		parts[i] = strconv.FormatUint(uint64(id), 10)
	}
	http.SetCookie(w, &http.Cookie{
		Name:     recentCookie,
		Value:    strings.Join(parts, "-"),
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   s.isHTTPS(r),
		MaxAge:   30 * 24 * 3600,
	})
}

// lastVisitedPosts resuelve los IDs de la cookie contra la base, preservando el orden.
func (s *Server) lastVisitedPosts(r *http.Request) ([]VisitedPost, error) {
	ids := readRecentIDs(r)
	if len(ids) == 0 {
		return []VisitedPost{}, nil
	}
	var posts []models.Post
	if err := s.db.Where("id IN ?", ids).Find(&posts).Error; err != nil {
		return nil, err
	}
	byID := make(map[uint]models.Post, len(posts))
	for _, p := range posts {
		byID[p.ID] = p
	}
	out := make([]VisitedPost, 0, len(ids))
	for _, id := range ids {
		p, ok := byID[id]
		if !ok {
			continue
		}
		title := p.Title
		if title == "" {
			title = preview(p.Content, 60)
		}
		out = append(out, VisitedPost{ID: p.ID, Title: title})
	}
	return out, nil
}

// communitiesByActivity ordena las comunidades por cantidad de posts (desc) y nombre.
func communitiesByActivity(communities []models.Community, counts map[uint]int64, limit int) []CommunityView {
	sorted := make([]models.Community, len(communities))
	copy(sorted, communities)
	sort.SliceStable(sorted, func(i, j int) bool {
		ci, cj := counts[sorted[i].ID], counts[sorted[j].ID]
		if ci != cj {
			return ci > cj
		}
		return sorted[i].Name < sorted[j].Name
	})
	if limit > len(sorted) {
		limit = len(sorted)
	}
	out := make([]CommunityView, 0, limit)
	for _, c := range sorted[:limit] {
		out = append(out, CommunityView{Community: c, Posts: counts[c.ID]})
	}
	return out
}
