package db

import (
	"fmt"
	"log"
	"time"

	"gorm.io/gorm"

	"cdc/internal/auth"
	"cdc/internal/models"
)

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
	online := now - 120
	users := []models.User{
		{Username: "admin", PasswordHash: hash, Bio: "El fundador de esta movida.", LastSeen: online, CreatedAt: now - 86400*60},
		{Username: "retro", PasswordHash: hash, Bio: "Todo tiempo pasado fue mejor.", LastSeen: online, CreatedAt: now - 86400*55},
		{Username: "pixel", PasswordHash: hash, Bio: "Diseño de 8 bits.", LastSeen: online, CreatedAt: now - 86400*50},
		{Username: "tecla", PasswordHash: hash, Bio: "Escribo código y errores.", LastSeen: online, CreatedAt: now - 86400*45},
		{Username: "dama", PasswordHash: hash, Bio: "Música, arte y damascos.", LastSeen: now - 3600, CreatedAt: now - 86400*40},
		{Username: "gato", PasswordHash: hash, Bio: "Miau.", LastSeen: now - 3600, CreatedAt: now - 86400*35},
	}
	if err := gdb.Create(&users).Error; err != nil {
		return err
	}
	communities := []models.Community{
		{Slug: "tecnologia", Name: "Tecnología", Description: "Gadgets, hardware y futuro.", CreatedAt: now - 86400*60},
		{Slug: "programacion", Name: "Programación", Description: "Código, bugs y café.", CreatedAt: now - 86400*60},
		{Slug: "musica", Name: "Música", Description: "Discos, vinilos y ruido.", CreatedAt: now - 86400*60},
		{Slug: "arte", Name: "Arte", Description: "Píxeles, pinceles y cartón.", CreatedAt: now - 86400*60},
	}
	if err := gdb.Create(&communities).Error; err != nil {
		return err
	}
	t := func(h int) int64 { return now - int64(h)*3600 }
	posts := []models.Post{
		{AuthorID: users[0].ID, Kind: "long", Title: "Bienvenidos a cdc", Content: "Esta es una comunidad retro: posts cortos, posts largos, puntos y comunidades. Sin algoritmos, sin ruido, sin notificaciones invasivas.\n> voten, comenten y armen su timeline", CommunityID: &communities[0].ID, LastCommentAt: t(48), CreatedAt: t(48)},
		{AuthorID: users[1].ID, Kind: "short", Content: "¿Alguien más extraña el internet de los 2000?", CommunityID: &communities[0].ID, LastCommentAt: t(47), CreatedAt: t(47)},
		{AuthorID: users[2].ID, Kind: "short", Content: "Terminé el sprite de mi juego. 16 colores, como debe ser.", CommunityID: &communities[3].ID, LastCommentAt: t(46), CreatedAt: t(46)},
		{AuthorID: users[3].ID, Kind: "long", Title: "Go vs Python para un sitio liviano", Content: "Después de este proyecto, no vuelvo atrás: un binario de 15 MB, cero dependencias de runtime y arranque instantáneo. Para una página así, no hace falta más.", CommunityID: &communities[1].ID, LastCommentAt: t(45), CreatedAt: t(45)},
		{AuthorID: users[4].ID, Kind: "long", Title: "Los mejores discos de 1979", Content: "Una lista que no te puedes perder: Unknown Pleasures, Highway to Hell, The Wall... La época dorada del vinilo.", CommunityID: &communities[2].ID, LastCommentAt: t(40), CreatedAt: t(40)},
		{AuthorID: users[5].ID, Kind: "short", Content: "miau miau miau", CommunityID: &communities[2].ID, LastCommentAt: t(39), CreatedAt: t(39)},
		{AuthorID: users[1].ID, Kind: "short", Content: "La web 2.0 fue un error. La 1.0 era perfecta.", CommunityID: &communities[0].ID, LastCommentAt: t(38), CreatedAt: t(38)},
		{AuthorID: users[2].ID, Kind: "long", Title: "Pixel art en la terminal", Content: "Con caracteres bloque se puede hacer de todo: sprites, mapas y hasta animaciones. Lo único que necesitás es paciencia y un buen font mono.", CommunityID: &communities[3].ID, LastCommentAt: t(30), CreatedAt: t(30)},
		{AuthorID: users[3].ID, Kind: "short", Content: "SQLite no necesita permiso para ser genial.", CommunityID: &communities[1].ID, LastCommentAt: t(29), CreatedAt: t(29)},
		{AuthorID: users[4].ID, Kind: "short", Content: "El damasco es el color más infravalorado.", CommunityID: &communities[3].ID, LastCommentAt: t(28), CreatedAt: t(28)},
		{AuthorID: users[0].ID, Kind: "short", Content: "Voten posts, sigan usuarios, armen su timeline.", CommunityID: &communities[0].ID, LastCommentAt: t(20), CreatedAt: t(20)},
		{AuthorID: users[2].ID, Kind: "short", Content: "Prueben el modo sin red: todo carga igual.", CommunityID: &communities[1].ID, LastCommentAt: t(19), CreatedAt: t(19)},
		{AuthorID: users[1].ID, Kind: "long", Title: "Guía: armar una página retro", Content: "Colores sólidos, bordes cuadrados y cero JavaScript de frameworks. El secreto es la moderación: menos estilos, más carácter.", CommunityID: &communities[0].ID, LastCommentAt: t(12), CreatedAt: t(12)},
		{AuthorID: users[5].ID, Kind: "short", Content: "Dormí 18 horas. Productividad máxima.", CommunityID: &communities[2].ID, LastCommentAt: t(8), CreatedAt: t(8)},
		{AuthorID: users[3].ID, Kind: "long", Title: "Índices y WAL: lo que aprendí", Content: "Nunca más una app sin índices explícitos. EXPLAIN QUERY PLAN debería ser obligatorio en el code review. Y WAL hace que SQLite vuele.", CommunityID: &communities[1].ID, LastCommentAt: t(3), CreatedAt: t(3)},
	}
	if err := gdb.Create(&posts).Error; err != nil {
		return err
	}
	votes := []models.Vote{
		{PostID: posts[0].ID, UserID: users[1].ID, Value: 1, CreatedAt: t(47)},
		{PostID: posts[0].ID, UserID: users[2].ID, Value: 1, CreatedAt: t(47)},
		{PostID: posts[0].ID, UserID: users[3].ID, Value: 1, CreatedAt: t(46)},
		{PostID: posts[1].ID, UserID: users[0].ID, Value: 1, CreatedAt: t(46)},
		{PostID: posts[1].ID, UserID: users[4].ID, Value: -1, CreatedAt: t(45)},
		{PostID: posts[3].ID, UserID: users[0].ID, Value: 1, CreatedAt: t(44)},
		{PostID: posts[3].ID, UserID: users[2].ID, Value: 1, CreatedAt: t(44)},
		{PostID: posts[4].ID, UserID: users[1].ID, Value: 1, CreatedAt: t(39)},
		{PostID: posts[4].ID, UserID: users[5].ID, Value: 1, CreatedAt: t(39)},
		{PostID: posts[5].ID, UserID: users[4].ID, Value: 1, CreatedAt: t(38)},
		{PostID: posts[7].ID, UserID: users[3].ID, Value: 1, CreatedAt: t(29)},
		{PostID: posts[7].ID, UserID: users[1].ID, Value: 1, CreatedAt: t(29)},
		{PostID: posts[12].ID, UserID: users[2].ID, Value: 1, CreatedAt: t(11)},
		{PostID: posts[12].ID, UserID: users[3].ID, Value: 1, CreatedAt: t(11)},
	}
	if err := gdb.Create(&votes).Error; err != nil {
		return err
	}
	follows := []models.Follow{
		{FollowerID: users[1].ID, FolloweeID: users[0].ID, CreatedAt: t(46)},
		{FollowerID: users[2].ID, FolloweeID: users[1].ID, CreatedAt: t(45)},
		{FollowerID: users[3].ID, FolloweeID: users[4].ID, CreatedAt: t(40)},
		{FollowerID: users[4].ID, FolloweeID: users[1].ID, CreatedAt: t(40)},
	}
	if err := gdb.Create(&follows).Error; err != nil {
		return err
	}
	comments := []models.Comment{
		{PostID: posts[0].ID, AuthorID: users[1].ID, Content: "¡Buena idea la paleta damasco!", CreatedAt: t(47)},
		{PostID: posts[0].ID, AuthorID: users[2].ID, Content: "¿Y el modo oscuro? No, mentira, todo sólido.", CreatedAt: t(46)},
		{PostID: posts[3].ID, AuthorID: users[0].ID, Content: "Coincido: un binario solo, sin runtime.", CreatedAt: t(44)},
		{PostID: posts[12].ID, AuthorID: users[4].ID, Content: "Aplicando la guía a mi página ya.", CreatedAt: t(11)},
	}
	if err := gdb.Create(&comments).Error; err != nil {
		return err
	}
	reply := models.Comment{
		PostID: posts[0].ID, AuthorID: users[3].ID, ParentID: &comments[0].ID,
		Content:   fmt.Sprintf(">>%d totalmente, y encima es liviano", comments[0].ID),
		CreatedAt: t(45),
	}
	if err := gdb.Create(&reply).Error; err != nil {
		return err
	}
	commentVotes := []models.CommentVote{
		{CommentID: comments[0].ID, UserID: users[2].ID, Value: 1, CreatedAt: t(46)},
		{CommentID: comments[0].ID, UserID: users[3].ID, Value: 1, CreatedAt: t(46)},
		{CommentID: comments[1].ID, UserID: users[1].ID, Value: 1, CreatedAt: t(45)},
		{CommentID: reply.ID, UserID: users[4].ID, Value: 1, CreatedAt: t(44)},
	}
	if err := gdb.Create(&commentVotes).Error; err != nil {
		return err
	}
	communityFollows := []models.CommunityFollow{
		{UserID: users[1].ID, CommunityID: communities[0].ID, CreatedAt: t(46)},
		{UserID: users[1].ID, CommunityID: communities[2].ID, CreatedAt: t(46)},
		{UserID: users[2].ID, CommunityID: communities[3].ID, CreatedAt: t(44)},
		{UserID: users[3].ID, CommunityID: communities[1].ID, CreatedAt: t(42)},
		{UserID: users[4].ID, CommunityID: communities[2].ID, CreatedAt: t(38)},
	}
	if err := gdb.Create(&communityFollows).Error; err != nil {
		return err
	}
	// Guardados demo: alimentan la pestaña de guardados del perfil.
	saved := []models.SavedPost{
		{UserID: users[0].ID, PostID: posts[4].ID, CreatedAt: t(39)},
		{UserID: users[1].ID, PostID: posts[4].ID, CreatedAt: t(38)},
		{UserID: users[3].ID, PostID: posts[7].ID, CreatedAt: t(28)},
		{UserID: users[4].ID, PostID: posts[0].ID, CreatedAt: t(20)},
	}
	if err := gdb.Create(&saved).Error; err != nil {
		return err
	}
	// Ocultos, bloqueos, preferencias, mensajes, avisos y visitas: dan vida a
	// las features que no se pueden probar solo con posts (dama bloqueó a
	// gato, así que tampoco se ven entre ellos).
	hidden := []models.HiddenPost{
		{UserID: users[3].ID, PostID: posts[5].ID, CreatedAt: t(25)},
	}
	if err := gdb.Create(&hidden).Error; err != nil {
		return err
	}
	blocks := []models.Block{
		{BlockerID: users[4].ID, BlockedID: users[5].ID, CreatedAt: t(24)},
	}
	if err := gdb.Create(&blocks).Error; err != nil {
		return err
	}
	prefs := []models.UserPrefs{{
		UserID:            users[4].ID,
		NotifyPostVote:    true,
		NotifyCommentVote: true,
		NotifyComment:     false,
		NotifyReply:       true,
		NotifyFollow:      true,
		WhoCanMessage:     models.MsgTodos,
	}}
	if err := gdb.Create(&prefs).Error; err != nil {
		return err
	}
	messages := []models.Message{
		{FromID: users[1].ID, ToID: users[0].ID, Body: "¿viste el post de índices?", CreatedAt: t(6)},
		{FromID: users[0].ID, ToID: users[1].ID, Body: "sí, lo guardé para leerlo de nuevo", CreatedAt: t(5)},
	}
	if err := gdb.Create(&messages).Error; err != nil {
		return err
	}
	notifications := []models.Notification{
		{UserID: users[0].ID, ActorID: users[1].ID, Kind: models.NotifyPostVote, PostID: &posts[0].ID, CreatedAt: t(21)},
		{UserID: users[0].ID, ActorID: users[2].ID, Kind: models.NotifyPostVote, PostID: &posts[0].ID, CreatedAt: t(21)},
		{UserID: users[0].ID, ActorID: users[1].ID, Kind: models.NotifyComment, PostID: &posts[0].ID, CommentID: &comments[0].ID, CreatedAt: t(20)},
		{UserID: users[1].ID, ActorID: users[3].ID, Kind: models.NotifyCommentVote, PostID: &posts[0].ID, CommentID: &comments[0].ID, CreatedAt: t(20)},
		{UserID: users[0].ID, ActorID: users[1].ID, Kind: models.NotifyFollow, CreatedAt: t(18)},
	}
	if err := gdb.Create(&notifications).Error; err != nil {
		return err
	}
	// Visitas de la última semana para que "popular" de /comunidades tenga
	// ranking desde el arranque.
	day := func(offset int) string { return time.Now().AddDate(0, 0, -offset).Format("2006-01-02") }
	visits := []models.CommunityVisit{
		{CommunityID: communities[0].ID, Day: day(1), Visits: 6},
		{CommunityID: communities[0].ID, Day: day(0), Visits: 2},
		{CommunityID: communities[1].ID, Day: day(2), Visits: 4},
		{CommunityID: communities[2].ID, Day: day(1), Visits: 9},
		{CommunityID: communities[3].ID, Day: day(3), Visits: 3},
	}
	if err := gdb.Create(&visits).Error; err != nil {
		return err
	}
	if err := gdb.Exec(`UPDATE posts SET points = COALESCE((SELECT SUM(value) FROM votes WHERE votes.post_id = posts.id), 0)`).Error; err != nil {
		return err
	}
	if err := gdb.Exec(`UPDATE comments SET points = COALESCE((SELECT SUM(value) FROM comment_votes WHERE comment_votes.comment_id = comments.id), 0)`).Error; err != nil {
		return err
	}
	if err := gdb.Exec(`UPDATE posts SET last_comment_at = MAX(created_at, COALESCE((SELECT MAX(created_at) FROM comments WHERE comments.post_id = posts.id), created_at))`).Error; err != nil {
		return err
	}
	return nil
}
