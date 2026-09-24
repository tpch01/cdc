package db

import (
	"fmt"
	"log"
	"time"

	"gorm.io/gorm"

	"cdc/internal/auth"
	"cdc/internal/models"
)

// Seed carga el dataset demo (ver seed_data.go) en una base vacía. Corre solo
// en dev y es idempotente: con datos existentes no toca nada. Todas las
// cuentas usan la contraseña demo1234. Los posts largos llevan varios
// párrafos, greentext y algún quotelink: se lucen al abrir el detalle.
func Seed(gdb *gorm.DB) error {
	var count int64
	if err := gdb.Model(&models.User{}).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	log.Println("seed: creando datos demo")
	now := models.Now()
	hash, err := auth.HashPassword("demo1234")
	if err != nil {
		return err
	}
	users, err := seedUsers(gdb, hash, now)
	if err != nil {
		return err
	}
	communities, err := seedCommunities(gdb, now)
	if err != nil {
		return err
	}
	posts, err := seedPosts(gdb, users, communities, now)
	if err != nil {
		return err
	}
	comments, err := seedComments(gdb, users, posts, now)
	if err != nil {
		return err
	}
	if err := seedVotes(gdb, users, posts, comments); err != nil {
		return err
	}
	if err := seedSocial(gdb, users, communities, posts, now); err != nil {
		return err
	}
	if err := seedInbox(gdb, users, posts, comments, now); err != nil {
		return err
	}
	if err := seedReports(gdb, users, posts, comments, now); err != nil {
		return err
	}
	if err := seedVisits(gdb, communities); err != nil {
		return err
	}
	return recomputeDemo(gdb)
}

func userIDs(users []models.User) map[string]uint {
	ids := make(map[string]uint, len(users))
	for _, u := range users {
		ids[u.Username] = u.ID
	}
	return ids
}

func communityIDs(communities []models.Community) map[string]uint {
	ids := make(map[string]uint, len(communities))
	for _, c := range communities {
		ids[c.Slug] = c.ID
	}
	return ids
}

func seedUsers(gdb *gorm.DB, hash string, now int64) ([]models.User, error) {
	users := make([]models.User, len(demoUsers))
	for i, d := range demoUsers {
		users[i] = models.User{
			Username:     d.Username,
			PasswordHash: hash,
			Bio:          d.Bio,
			LastSeen:     now - int64(d.SeenMins)*60,
			CreatedAt:    now - int64(d.DaysAgo)*86400,
		}
	}
	return users, gdb.Create(&users).Error
}

func seedCommunities(gdb *gorm.DB, now int64) ([]models.Community, error) {
	communities := make([]models.Community, len(demoCommunities))
	for i, d := range demoCommunities {
		communities[i] = models.Community{
			Slug:        d.Slug,
			Name:        d.Name,
			Description: d.Description,
			CreatedAt:   now - int64(90-i*5)*86400,
		}
	}
	return communities, gdb.Create(&communities).Error
}

func seedPosts(gdb *gorm.DB, users []models.User, communities []models.Community, now int64) ([]models.Post, error) {
	uid := userIDs(users)
	cid := communityIDs(communities)
	posts := make([]models.Post, len(demoPosts))
	for i, d := range demoPosts {
		created := now - int64(d.HoursAgo)*3600
		community := cid[d.Community]
		posts[i] = models.Post{
			AuthorID:      uid[d.Author],
			Kind:          d.Kind,
			Title:         d.Title,
			Content:       d.Content,
			CommunityID:   &community,
			LastCommentAt: created,
			CreatedAt:     created,
		}
		if d.Edited {
			edited := created + 2*3600
			posts[i].EditedAt = &edited
		}
	}
	return posts, gdb.Create(&posts).Error
}

// seedComments crea los comentarios en orden: cada respuesta ya tiene a su
// padre insertado y la cita puede usar su ID real.
func seedComments(gdb *gorm.DB, users []models.User, posts []models.Post, now int64) ([]models.Comment, error) {
	uid := userIDs(users)
	comments := make([]models.Comment, len(demoComments))
	for i, d := range demoComments {
		c := models.Comment{
			PostID:    posts[d.Post].ID,
			AuthorID:  uid[d.Author],
			Content:   d.Body,
			CreatedAt: now - int64(d.HoursAgo)*3600,
		}
		if d.Parent >= 0 {
			parent := comments[d.Parent]
			c.ParentID = &parent.ID
			if d.Quote {
				c.Content = fmt.Sprintf(">>%d %s", parent.ID, d.Body)
			}
		}
		if err := gdb.Create(&c).Error; err != nil {
			return nil, err
		}
		comments[i] = c
	}
	return comments, nil
}

// seedVotes reparte votos de forma determinista: cada post recibe entre 6 y 17
// votos (algunos negativos) y los comentarios entre 0 y 6. Los autores con más
// llegada convocan más votantes, para que puntos y rangos tengan variedad.
func seedVotes(gdb *gorm.DB, users []models.User, posts []models.Post, comments []models.Comment) error {
	llegada := map[string]int{"tecla": 9, "admin": 8, "retro": 5, "kernel": 4, "dama": 4}
	names := map[uint]string{}
	for _, u := range users {
		names[u.ID] = u.Username
	}
	maxVotes := len(users) - 1

	var votes []models.Vote
	for i, p := range posts {
		n := 6 + (i*7)%9 + llegada[names[p.AuthorID]]
		if n > maxVotes {
			n = maxVotes
		}
		seen := map[uint]bool{p.AuthorID: true}
		for k := 0; k < n; k++ {
			voter := users[(i*5+k*7+3)%len(users)]
			if seen[voter.ID] {
				continue
			}
			seen[voter.ID] = true
			value := 1
			if k == n-1 && i%3 == 2 {
				value = -1
			}
			votes = append(votes, models.Vote{
				PostID: p.ID, UserID: voter.ID, Value: value,
				CreatedAt: p.CreatedAt + int64(k+1)*120,
			})
		}
	}
	if err := gdb.CreateInBatches(&votes, 200).Error; err != nil {
		return err
	}

	var commentVotes []models.CommentVote
	for i, c := range comments {
		n := (i * 5) % 7
		seen := map[uint]bool{c.AuthorID: true}
		for k := 0; k < n; k++ {
			voter := users[(i*3+k*5+1)%len(users)]
			if seen[voter.ID] {
				continue
			}
			seen[voter.ID] = true
			commentVotes = append(commentVotes, models.CommentVote{
				CommentID: c.ID, UserID: voter.ID, Value: 1,
				CreatedAt: c.CreatedAt + int64(k+1)*60,
			})
		}
	}
	return gdb.CreateInBatches(&commentVotes, 200).Error
}

// seedSocial cubre follows, comunidades seguidas, guardados, ocultos, bloqueos
// y preferencias de cuenta.
func seedSocial(gdb *gorm.DB, users []models.User, communities []models.Community, posts []models.Post, now int64) error {
	uid := userIDs(users)
	cid := communityIDs(communities)
	t := func(hours int) int64 { return now - int64(hours)*3600 }

	follows := []models.Follow{
		{FollowerID: uid["retro"], FolloweeID: uid["admin"], CreatedAt: t(46)},
		{FollowerID: uid["pixel"], FolloweeID: uid["retro"], CreatedAt: t(45)},
		{FollowerID: uid["tecla"], FolloweeID: uid["kernel"], CreatedAt: t(44)},
		{FollowerID: uid["kernel"], FolloweeID: uid["tecla"], CreatedAt: t(43)},
		{FollowerID: uid["dama"], FolloweeID: uid["vinilo"], CreatedAt: t(42)},
		{FollowerID: uid["vinilo"], FolloweeID: uid["dama"], CreatedAt: t(41)},
		{FollowerID: uid["sprite"], FolloweeID: uid["pixel"], CreatedAt: t(40)},
		{FollowerID: uid["anime"], FolloweeID: uid["michi"], CreatedAt: t(39)},
		{FollowerID: uid["michi"], FolloweeID: uid["gato"], CreatedAt: t(38)},
		{FollowerID: uid["libro"], FolloweeID: uid["dama"], CreatedAt: t(37)},
		{FollowerID: uid["hornero"], FolloweeID: uid["bruma"], CreatedAt: t(36)},
		{FollowerID: uid["bruma"], FolloweeID: uid["hornero"], CreatedAt: t(35)},
		{FollowerID: uid["consola"], FolloweeID: uid["retro"], CreatedAt: t(34)},
		{FollowerID: uid["mapa"], FolloweeID: uid["retro"], CreatedAt: t(33)},
		{FollowerID: uid["gato"], FolloweeID: uid["michi"], CreatedAt: t(32)},
		{FollowerID: uid["admin"], FolloweeID: uid["tecla"], CreatedAt: t(31)},
		{FollowerID: uid["pixel"], FolloweeID: uid["sprite"], CreatedAt: t(30)},
		{FollowerID: uid["sombra"], FolloweeID: uid["admin"], CreatedAt: t(29)},
		{FollowerID: uid["tinto"], FolloweeID: uid["retro"], CreatedAt: t(28)},
		{FollowerID: uid["tecla"], FolloweeID: uid["retro"], CreatedAt: t(27)},
	}
	if err := gdb.Create(&follows).Error; err != nil {
		return err
	}

	communityFollows := []models.CommunityFollow{
		{UserID: uid["admin"], CommunityID: cid["retro"], CreatedAt: t(50)},
		{UserID: uid["retro"], CommunityID: cid["tecnologia"], CreatedAt: t(49)},
		{UserID: uid["pixel"], CommunityID: cid["arte"], CreatedAt: t(48)},
		{UserID: uid["tecla"], CommunityID: cid["programacion"], CreatedAt: t(47)},
		{UserID: uid["dama"], CommunityID: cid["musica"], CreatedAt: t(46)},
		{UserID: uid["gato"], CommunityID: cid["videojuegos"], CreatedAt: t(45)},
		{UserID: uid["vinilo"], CommunityID: cid["musica"], CreatedAt: t(44)},
		{UserID: uid["sprite"], CommunityID: cid["videojuegos"], CreatedAt: t(43)},
		{UserID: uid["kernel"], CommunityID: cid["programacion"], CreatedAt: t(42)},
		{UserID: uid["anime"], CommunityID: cid["anime"], CreatedAt: t(41)},
		{UserID: uid["libro"], CommunityID: cid["libros"], CreatedAt: t(40)},
		{UserID: uid["michi"], CommunityID: cid["cocina"], CreatedAt: t(39)},
		{UserID: uid["hornero"], CommunityID: cid["cocina"], CreatedAt: t(38)},
		{UserID: uid["bruma"], CommunityID: cid["arte"], CreatedAt: t(37)},
		{UserID: uid["consola"], CommunityID: cid["retro"], CreatedAt: t(36)},
		{UserID: uid["mapa"], CommunityID: cid["retro"], CreatedAt: t(35)},
	}
	if err := gdb.Create(&communityFollows).Error; err != nil {
		return err
	}

	saves := []models.SavedPost{
		{UserID: uid["admin"], PostID: posts[13].ID, CreatedAt: t(48)},
		{UserID: uid["retro"], PostID: posts[11].ID, CreatedAt: t(47)},
		{UserID: uid["tecla"], PostID: posts[30].ID, CreatedAt: t(44)},
		{UserID: uid["dama"], PostID: posts[45].ID, CreatedAt: t(40)},
		{UserID: uid["kernel"], PostID: posts[9].ID, CreatedAt: t(38)},
		{UserID: uid["libro"], PostID: posts[11].ID, CreatedAt: t(30)},
		{UserID: uid["pixel"], PostID: posts[34].ID, CreatedAt: t(24)},
		{UserID: uid["sprite"], PostID: posts[16].ID, CreatedAt: t(20)},
		{UserID: uid["bruma"], PostID: posts[30].ID, CreatedAt: t(12)},
		{UserID: uid["michi"], PostID: posts[24].ID, CreatedAt: t(10)},
	}
	if err := gdb.Create(&saves).Error; err != nil {
		return err
	}

	hidden := []models.HiddenPost{
		{UserID: uid["tecla"], PostID: posts[19].ID, CreatedAt: t(25)},
		{UserID: uid["gato"], PostID: posts[6].ID, CreatedAt: t(20)},
	}
	if err := gdb.Create(&hidden).Error; err != nil {
		return err
	}

	blocks := []models.Block{
		{BlockerID: uid["dama"], BlockedID: uid["gato"], CreatedAt: t(24)},
	}
	if err := gdb.Create(&blocks).Error; err != nil {
		return err
	}

	prefs := []models.UserPrefs{
		{UserID: uid["dama"], NotifyPostVote: true, NotifyCommentVote: true, NotifyComment: false,
			NotifyReply: true, NotifyFollow: true, WhoCanMessage: models.MsgTodos},
		{UserID: uid["kernel"], NotifyPostVote: true, NotifyCommentVote: true, NotifyComment: true,
			NotifyReply: true, NotifyFollow: false, WhoCanMessage: models.MsgSeguidos},
		{UserID: uid["michi"], NotifyPostVote: true, NotifyCommentVote: false, NotifyComment: true,
			NotifyReply: true, NotifyFollow: true, WhoCanMessage: models.MsgTodos, HideOnline: true},
		{UserID: uid["libro"], NotifyPostVote: true, NotifyCommentVote: true, NotifyComment: true,
			NotifyReply: true, NotifyFollow: true, WhoCanMessage: models.MsgTodos, ProfileNoindex: true},
		{UserID: uid["bruma"], NotifyPostVote: true, NotifyCommentVote: true, NotifyComment: true,
			NotifyReply: true, NotifyFollow: true, WhoCanMessage: models.MsgNadie},
	}
	return gdb.Create(&prefs).Error
}

// seedInbox crea los mensajes privados y los avisos: algunos quedan sin leer
// para que el header muestre el contador.
func seedInbox(gdb *gorm.DB, users []models.User, posts []models.Post, comments []models.Comment, now int64) error {
	uid := userIDs(users)
	t := func(hours int) int64 { return now - int64(hours)*3600 }

	messages := make([]models.Message, len(demoMessages))
	for i, d := range demoMessages {
		m := models.Message{
			FromID: uid[d.From], ToID: uid[d.To], Body: d.Body, CreatedAt: t(d.HoursAgo),
		}
		if d.Read {
			read := t(d.HoursAgo - 1)
			m.ReadAt = &read
		}
		messages[i] = m
	}
	if err := gdb.Create(&messages).Error; err != nil {
		return err
	}

	notifications := make([]models.Notification, len(demoNotifications))
	for i, d := range demoNotifications {
		n := models.Notification{
			UserID: uid[d.User], ActorID: uid[d.Actor], Kind: d.Kind, CreatedAt: t(d.HoursAgo),
		}
		if d.Post >= 0 {
			postID := posts[d.Post].ID
			n.PostID = &postID
		}
		if d.Comment >= 0 {
			commentID := comments[d.Comment].ID
			n.CommentID = &commentID
		}
		if d.Read {
			read := t(d.HoursAgo - 1)
			n.ReadAt = &read
		}
		notifications[i] = n
	}
	return gdb.Create(&notifications).Error
}

func seedReports(gdb *gorm.DB, users []models.User, posts []models.Post, comments []models.Comment, now int64) error {
	uid := userIDs(users)
	reports := make([]models.Report, len(demoReports))
	for i, d := range demoReports {
		r := models.Report{
			ReporterID: uid[d.Reporter],
			Reason:     d.Reason,
			CreatedAt:  now - int64(d.HoursAgo)*3600,
		}
		if d.Post >= 0 {
			postID := posts[d.Post].ID
			r.PostID = &postID
		}
		if d.Comment >= 0 {
			commentID := comments[d.Comment].ID
			r.CommentID = &commentID
		}
		reports[i] = r
	}
	return gdb.Create(&reports).Error
}

// seedVisits reparte visitas de la última semana para que el "popular" de
// /comunidades tenga ranking desde el arranque.
func seedVisits(gdb *gorm.DB, communities []models.Community) error {
	cid := communityIDs(communities)
	day := func(daysAgo int) string {
		return time.Now().AddDate(0, 0, -daysAgo).Format("2006-01-02")
	}
	visits := []models.CommunityVisit{
		{CommunityID: cid["retro"], Day: day(1), Visits: 34},
		{CommunityID: cid["retro"], Day: day(0), Visits: 12},
		{CommunityID: cid["retro"], Day: day(2), Visits: 21},
		{CommunityID: cid["programacion"], Day: day(1), Visits: 28},
		{CommunityID: cid["programacion"], Day: day(0), Visits: 9},
		{CommunityID: cid["programacion"], Day: day(2), Visits: 17},
		{CommunityID: cid["videojuegos"], Day: day(2), Visits: 22},
		{CommunityID: cid["videojuegos"], Day: day(1), Visits: 15},
		{CommunityID: cid["musica"], Day: day(1), Visits: 19},
		{CommunityID: cid["musica"], Day: day(3), Visits: 8},
		{CommunityID: cid["tecnologia"], Day: day(1), Visits: 16},
		{CommunityID: cid["tecnologia"], Day: day(0), Visits: 5},
		{CommunityID: cid["anime"], Day: day(2), Visits: 14},
		{CommunityID: cid["arte"], Day: day(3), Visits: 11},
		{CommunityID: cid["cocina"], Day: day(1), Visits: 9},
		{CommunityID: cid["libros"], Day: day(4), Visits: 7},
	}
	return gdb.Create(&visits).Error
}

// recomputeDemo denormaliza puntos y bump: el seed inserta votos y comentarios
// crudos, y los contadores se calculan una sola vez al final.
func recomputeDemo(gdb *gorm.DB) error {
	if err := gdb.Exec(`UPDATE posts SET points = COALESCE((SELECT SUM(value) FROM votes WHERE votes.post_id = posts.id), 0)`).Error; err != nil {
		return err
	}
	if err := gdb.Exec(`UPDATE comments SET points = COALESCE((SELECT SUM(value) FROM comment_votes WHERE comment_votes.comment_id = comments.id), 0)`).Error; err != nil {
		return err
	}
	return gdb.Exec(`UPDATE posts SET last_comment_at = MAX(created_at, COALESCE((SELECT MAX(created_at) FROM comments WHERE comments.post_id = posts.id), created_at))`).Error
}
