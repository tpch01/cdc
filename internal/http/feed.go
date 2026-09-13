package http

import (
	"fmt"
	"strconv"
	"strings"

	"cdc/internal/models"
)

const feedLimit = 20

type FeedPost struct {
	models.Post
	AuthorUsername string
	CommunitySlug  string
	CommunityName  string
	CommentCount   int64
	MyVote         int
}

type FeedData struct {
	Page
	Tab             string
	Posts           []FeedPost
	Cursor          string
	MoreURL         string
	HasMore         bool
	Communities     []models.Community
	FollowingUsers  []models.User
	MyCommunities   []models.Community
	Suggestions     []models.User
	PostErr         string
}

// feedQuery devuelve una página de posts (hasta feedLimit+1), el cursor del
// próximo request y si hay más. tab ∈ {recientes, populares, siguiendo}.
func (s *Server) feedQuery(tab, cursor string, uid uint) ([]models.Post, string, bool, error) {
	q := s.db.Model(&models.Post{}).Limit(feedLimit + 1)
	var next string
	switch tab {
	case "populares":
		p, id := parsePopularCursor(cursor)
		if cursor != "" {
			q = q.Where("points < ? OR (points = ? AND id < ?)", p, p, id)
		}
		q = q.Order("points DESC, id DESC")
	case "siguiendo":
		q = q.Joins("JOIN follows ON follows.followee_id = posts.author_id AND follows.follower_id = ?", uid)
		if cursor != "" {
			q = q.Where("posts.id < ?", parseID(cursor))
		}
		q = q.Order("posts.created_at DESC, posts.id DESC")
	default:
		tab = "recientes"
		if cursor != "" {
			q = q.Where("id < ?", parseID(cursor))
		}
		q = q.Order("created_at DESC, id DESC")
	}
	var posts []models.Post
	if err := q.Find(&posts).Error; err != nil {
		return nil, "", false, err
	}
	hasMore := len(posts) > feedLimit
	if hasMore {
		posts = posts[:feedLimit]
	}
	if len(posts) > 0 {
		last := posts[len(posts)-1]
		if tab == "populares" {
			next = fmt.Sprintf("%d-%d", last.Points, last.ID)
		} else {
			next = strconv.FormatUint(uint64(last.ID), 10)
		}
	}
	return posts, next, hasMore, nil
}

func parseID(cursor string) uint {
	id, _ := strconv.ParseUint(cursor, 10, 64)
	return uint(id)
}

func parsePopularCursor(cursor string) (int, uint) {
	parts := strings.SplitN(cursor, "-", 2)
	if len(parts) != 2 {
		return 1<<31 - 1, 1<<63 - 1
	}
	p, _ := strconv.Atoi(parts[0])
	id, _ := strconv.ParseUint(parts[1], 10, 64)
	return p, uint(id)
}

// enrich agrega autor, comunidad, contador de comentarios y mi voto.
func (s *Server) enrich(posts []models.Post, uid uint) []FeedPost {
	out := make([]FeedPost, 0, len(posts))
	if len(posts) == 0 {
		return out
	}
	authorIDs := make([]uint, 0, len(posts))
	commIDs := make([]uint, 0, len(posts))
	for _, p := range posts {
		authorIDs = append(authorIDs, p.AuthorID)
		if p.CommunityID != nil {
			commIDs = append(commIDs, *p.CommunityID)
		}
	}
	var authors []models.User
	s.db.Where("id IN ?", authorIDs).Find(&authors)
	authorByID := map[uint]models.User{}
	for _, a := range authors {
		authorByID[a.ID] = a
	}
	var comms []models.Community
	if len(commIDs) > 0 {
		s.db.Where("id IN ?", commIDs).Find(&comms)
	}
	commByID := map[uint]models.Community{}
	for _, c := range comms {
		commByID[c.ID] = c
	}
	var counts []struct {
		PostID uint
		Total  int64
	}
	s.db.Model(&models.Comment{}).Select("post_id, COUNT(*) AS total").
		Where("post_id IN ?", postIDs(posts)).Group("post_id").Scan(&counts)
	countByPost := map[uint]int64{}
	for _, c := range counts {
		countByPost[c.PostID] = c.Total
	}
	voteByPost := map[uint]int{}
	if uid != 0 {
		var votes []models.Vote
		s.db.Where("user_id = ? AND post_id IN ?", uid, postIDs(posts)).Find(&votes)
		for _, v := range votes {
			voteByPost[v.PostID] = v.Value
		}
	}
	for _, p := range posts {
		fp := FeedPost{Post: p, CommentCount: countByPost[p.ID], MyVote: voteByPost[p.ID]}
		if a, ok := authorByID[p.AuthorID]; ok {
			fp.AuthorUsername = a.Username
		}
		if p.CommunityID != nil {
			if c, ok := commByID[*p.CommunityID]; ok {
				fp.CommunitySlug = c.Slug
				fp.CommunityName = c.Name
			}
		}
		out = append(out, fp)
	}
	return out
}

func postIDs(posts []models.Post) []uint {
	ids := make([]uint, 0, len(posts))
	for _, p := range posts {
		ids = append(ids, p.ID)
	}
	return ids
}