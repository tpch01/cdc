package server

import (
	"sync"
	"testing"

	"gorm.io/gorm"

	"cdc/internal/dbtest"
	"cdc/internal/models"
)

func newVotePost(t *testing.T, gdb *gorm.DB) uint {
	t.Helper()
	p := models.Post{AuthorID: 1, Kind: models.KindShort, Content: "votable", CreatedAt: models.Now()}
	if err := gdb.Create(&p).Error; err != nil {
		t.Fatal(err)
	}
	return p.ID
}

func TestToggleVoteTransitions(t *testing.T) {
	gdb := dbtest.OpenTest(t)
	postID := newVotePost(t, gdb)

	const uid = 2
	where := "post_id = ? AND user_id = ?"
	args := []any{postID, uint(uid)}
	build := func() *models.Vote {
		return &models.Vote{PostID: postID, UserID: uid, Value: 1, CreatedAt: models.Now()}
	}
	valueOf := func(v *models.Vote) int { return v.Value }

	remove, delta, err := toggleVote[models.Vote](gdb, where, args, build, valueOf, 1)
	if err != nil || remove || delta != 1 {
		t.Fatalf("crear: remove=%v delta=%d err=%v", remove, delta, err)
	}
	remove, delta, err = toggleVote[models.Vote](gdb, where, args, build, valueOf, 1)
	if err != nil || !remove || delta != -1 {
		t.Fatalf("toggle off: remove=%v delta=%d err=%v", remove, delta, err)
	}
	remove, delta, err = toggleVote[models.Vote](gdb, where, args, build, valueOf, 1)
	if err != nil || remove || delta != 1 {
		t.Fatalf("recrear: remove=%v delta=%d err=%v", remove, delta, err)
	}
	remove, delta, err = toggleVote[models.Vote](gdb, where, args, build, valueOf, -1)
	if err != nil || remove || delta != -2 {
		t.Fatalf("voto opuesto: remove=%v delta=%d err=%v", remove, delta, err)
	}
	var v models.Vote
	if err := gdb.Where("post_id = ? AND user_id = ?", postID, uid).First(&v).Error; err != nil {
		t.Fatal(err)
	}
	if v.Value != -1 {
		t.Fatalf("el voto debería quedar en -1, es %d", v.Value)
	}
}

func TestToggleVoteConcurrent(t *testing.T) {
	gdb := dbtest.OpenTest(t)
	postID := newVotePost(t, gdb)

	const voters = 8
	errCh := make(chan error, voters)
	var wg sync.WaitGroup
	for i := 0; i < voters; i++ {
		wg.Add(1)
		go func(uid uint) {
			defer wg.Done()
			err := gdb.Transaction(func(tx *gorm.DB) error {
				_, delta, err := toggleVote[models.Vote](tx,
					"post_id = ? AND user_id = ?", []any{postID, uid},
					func() *models.Vote {
						return &models.Vote{PostID: postID, UserID: uid, Value: 1, CreatedAt: models.Now()}
					},
					func(v *models.Vote) int { return v.Value }, 1)
				if err != nil {
					return err
				}
				return tx.Model(&models.Post{}).Where("id = ?", postID).
					UpdateColumn("points", gorm.Expr("points + ?", delta)).Error
			})
			if err != nil {
				errCh <- err
			}
		}(uint(i + 1))
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Fatal(err)
	}

	var post models.Post
	if err := gdb.First(&post, postID).Error; err != nil {
		t.Fatal(err)
	}
	if post.Points != voters {
		t.Fatalf("points=%d, esperaba %d", post.Points, voters)
	}
	var n int64
	if err := gdb.Model(&models.Vote{}).Where("post_id = ?", postID).Count(&n).Error; err != nil {
		t.Fatal(err)
	}
	if n != voters {
		t.Fatalf("votes=%d, esperaba %d", n, voters)
	}
}
