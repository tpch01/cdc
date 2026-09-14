package server

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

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
	Page       int
	TotalPages int
	Links      []PageLink
	PrevURL    string
	NextURL    string
}

func pagination(page int, total int64, baseURL string) Pagination {
	totalPages := int((total + feedLimit - 1) / feedLimit)
	if totalPages < 1 {
		totalPages = 1
	}
	p := Pagination{Page: page, TotalPages: totalPages}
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
