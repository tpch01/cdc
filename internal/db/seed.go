package db

import (
	"log"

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
	users := []models.User{
		{Username: "admin", PasswordHash: hash, Bio: "El fundador de esta movida.", CreatedAt: now - 86400*60},
		{Username: "retro", PasswordHash: hash, Bio: "Todo tiempo pasado fue mejor.", CreatedAt: now - 86400*55},
		{Username: "pixel", PasswordHash: hash, Bio: "Diseño de 8 bits.", CreatedAt: now - 86400*50},
		{Username: "tecla", PasswordHash: hash, Bio: "Escribo código y errores.", CreatedAt: now - 86400*45},
		{Username: "dama", PasswordHash: hash, Bio: "Música, arte y damascos.", CreatedAt: now - 86400*40},
		{Username: "gato", PasswordHash: hash, Bio: "Miau.", CreatedAt: now - 86400*35},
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
		{AuthorID: users[0].ID, Kind: "long", Title: "Bienvenidos a cdc", Content: "Esta es una comunidad retro: posts cortos, posts largos, puntos y comunidades. Sin algoritmos, sin ruido, sin notificaciones. Voten, comenten y armen su timeline.", CommunityID: &communities[0].ID, CreatedAt: t(48)},
		{AuthorID: users[1].ID, Kind: "short", Content: "¿Alguien más extraña el internet de los 2000?", CreatedAt: t(47)},
		{AuthorID: users[2].ID, Kind: "short", Content: "Terminé el sprite de mi juego. 16 colores, como debe ser.", CreatedAt: t(46)},
		{AuthorID: users[3].ID, Kind: "long", Title: "Go vs Python para un sitio liviano", Content: "Después de este proyecto, no vuelvo atrás: un binario de 15 MB, cero dependencias de runtime y arranque instantáneo. Para una página así, no hace falta más.", CommunityID: &communities[1].ID, CreatedAt: t(45)},
		{AuthorID: users[4].ID, Kind: "long", Title: "Los mejores discos de 1979", Content: "Una lista que no te podés perder: Unknown Pleasures, Highway to Hell, The Wall... La época dorada del vinilo.", CommunityID: &communities[2].ID, CreatedAt: t(40)},
		{AuthorID: users[5].ID, Kind: "short", Content: "miau miau miau", CreatedAt: t(39)},
		{AuthorID: users[1].ID, Kind: "short", Content: "La web 2.0 fue un error. La 1.0 era perfecta.", CreatedAt: t(38)},
		{AuthorID: users[2].ID, Kind: "long", Title: "Pixel art en la terminal", Content: "Con caracteres bloque se puede hacer de todo: sprites, mapas y hasta animaciones. Lo único que necesitás es paciencia y un buen font mono.", CommunityID: &communities[3].ID, CreatedAt: t(30)},
		{AuthorID: users[3].ID, Kind: "short", Content: "SQLite no necesita permiso para ser genial.", CreatedAt: t(29)},
		{AuthorID: users[4].ID, Kind: "short", Content: "El damasco es el color más infravalorado.", CreatedAt: t(28)},
		{AuthorID: users[0].ID, Kind: "short", Content: "Voten posts, sigan usuarios, armen su timeline.", CreatedAt: t(20)},
		{AuthorID: users[2].ID, Kind: "short", Content: "Prueben el modo sin red: todo carga igual.", CreatedAt: t(19)},
		{AuthorID: users[1].ID, Kind: "long", Title: "Guía: armar una página retro", Content: "Colores sólidos, bordes cuadrados y cero JavaScript de frameworks. El secreto es la moderación: menos estilos, más carácter.", CommunityID: &communities[0].ID, CreatedAt: t(12)},
		{AuthorID: users[5].ID, Kind: "short", Content: "Dormí 18 horas. Productividad máxima.", CreatedAt: t(8)},
		{AuthorID: users[3].ID, Kind: "long", Title: "Índices y WAL: lo que aprendí", Content: "Nunca más una app sin índices explícitos. EXPLAIN QUERY PLAN debería ser obligatorio en el code review. Y WAL hace que SQLite vuele.", CommunityID: &communities[1].ID, CreatedAt: t(3)},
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
	if err := gdb.Exec(`UPDATE posts SET points = COALESCE((SELECT SUM(value) FROM votes WHERE votes.post_id = posts.id), 0)`).Error; err != nil {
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
	return nil
}