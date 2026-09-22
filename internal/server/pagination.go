package server

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"gorm.io/gorm"
)

// pageQuery arma una consulta paginada: count() para el total y page() para
// la página. Casi siempre alcanza el mismo builder (sameQuery); se separan
// cuando el SELECT de columnas de la página no sirve para el COUNT.
type pageQuery struct {
	count func() *gorm.DB
	page  func() *gorm.DB
}

func sameQuery(base func() *gorm.DB) pageQuery {
	return pageQuery{count: base, page: base}
}

// paginate corre el COUNT y la página pedida sobre los builders del query.
// Si la página cae fuera de rango no ejecuta el OFFSET: el handler decide el 404.
func paginate[T any](q pageQuery, page, limit int) ([]T, int64, error) {
	var total int64
	if err := q.count().Count(&total).Error; err != nil {
		return nil, 0, err
	}
	offset := (page - 1) * limit
	if offset >= int(total) {
		return []T{}, total, nil
	}
	var rows []T
	if err := q.page().Limit(limit).Offset(offset).Find(&rows).Error; err != nil {
		return nil, 0, err
	}
	return rows, total, nil
}

// queryPage devuelve una página sin contar: para vistas sin pager que no
// deben pagar el COUNT (overview del perfil).
func queryPage[T any](base func() *gorm.DB, page, limit int) ([]T, error) {
	var rows []T
	if err := base().Limit(limit).Offset((page - 1) * limit).Find(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}

func parsePage(r *http.Request) int {
	p, _ := strconv.Atoi(r.URL.Query().Get("pagina"))
	if p < 1 {
		return 1
	}
	return p
}

type PageLink struct {
	Num     int
	URL     string
	Current bool
}

type Pagination struct {
	TotalPages int
	Page       int
	PerPage    int
	Links      []PageLink
	PrevURL    string
	NextURL    string
}

// Rank devuelve el número de puesto absoluto del ítem i (0-based) de la
// página: en /popular la lista sigue 21, 22, … en la segunda página.
func (p Pagination) Rank(i int) int {
	per := p.PerPage
	if per == 0 {
		per = feedLimit
	}
	return (p.Page-1)*per + i + 1
}

func pagination(page int, total int64, limit int, baseURL string) Pagination {
	totalPages := int((total + int64(limit) - 1) / int64(limit))
	if totalPages < 1 {
		totalPages = 1
	}
	p := Pagination{TotalPages: totalPages, Page: page, PerPage: limit}
	if page > 1 {
		p.PrevURL = pageURL(baseURL, page-1)
	}
	if page < totalPages {
		p.NextURL = pageURL(baseURL, page+1)
	}
	p.Links = pageWindow(page, totalPages, baseURL)
	return p
}

func pageWindow(page, totalPages int, baseURL string) []PageLink {
	if totalPages <= 9 {
		links := make([]PageLink, 0, totalPages)
		for i := 1; i <= totalPages; i++ {
			links = append(links, PageLink{Num: i, URL: pageURL(baseURL, i), Current: i == page})
		}
		return links
	}
	const window = 2
	links := make([]PageLink, 0, 9)
	gap := func() { links = append(links, PageLink{Num: 0}) }
	lo, hi := page-window, page+window
	if lo < 2 {
		lo = 2
	}
	if hi > totalPages-1 {
		hi = totalPages - 1
	}
	links = append(links, PageLink{Num: 1, URL: pageURL(baseURL, 1), Current: page == 1})
	if lo > 2 {
		gap()
	}
	for i := lo; i <= hi; i++ {
		links = append(links, PageLink{Num: i, URL: pageURL(baseURL, i), Current: i == page})
	}
	if hi < totalPages-1 {
		gap()
	}
	links = append(links, PageLink{Num: totalPages, URL: pageURL(baseURL, totalPages), Current: page == totalPages})
	return links
}

func pageURL(baseURL string, page int) string {
	sep := "?"
	if strings.Contains(baseURL, "?") {
		sep = "&"
	}
	return fmt.Sprintf("%s%spagina=%d", baseURL, sep, page)
}
