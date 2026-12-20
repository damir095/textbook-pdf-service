package storage

import (
	"context"
	"errors"
	"github.com/DATA-DOG/go-sqlmock"
	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"testing"
	"textbook/internal/models"
	"time"
)

func TestDocumentStore(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()
	s := Documents{db}
	mock.ExpectExec("INSERT INTO documents").WithArgs("id", "id.pdf", 2, true).WillReturnResult(sqlmock.NewResult(0, 1))
	if err = s.Add(ctx, "id", "id.pdf", 2, true); err != nil {
		t.Fatal(err)
	}
	mock.ExpectQuery("SELECT status").WithArgs("id").WillReturnRows(sqlmock.NewRows([]string{"status", "ready", "total", "error"}).AddRow("recognizing", 1, 2, ""))
	state, err := s.Status(ctx, "id")
	if err != nil || state.PagesReady != 1 {
		t.Fatal(state, err)
	}
	mock.ExpectQuery("SELECT id,path").WillReturnRows(sqlmock.NewRows([]string{"id", "path", "total", "force_ocr"}).AddRow("id", "id.pdf", 2, true))
	event, exists, err := s.Next(ctx)
	if err != nil || !exists || event.Path != "id.pdf" || !event.ForceOCR || event.Kind != models.DocumentUploaded {
		t.Fatal(event, err)
	}
	mock.ExpectExec("UPDATE documents SET dispatched").WithArgs("id").WillReturnResult(sqlmock.NewResult(0, 1))
	if err = s.Sent(ctx, "id"); err != nil {
		t.Fatal(err)
	}
	mock.ExpectExec("UPDATE documents SET status").WithArgs("id", "done", 2, "").WillReturnResult(sqlmock.NewResult(0, 1))
	if err = s.UpdateProgress(ctx, "id", models.DocumentStatus{Status: "done", PagesReady: 2}); err != nil {
		t.Fatal(err)
	}
	if err = mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
func TestPagesStorage(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()
	s := Pages{db}
	mock.ExpectExec("INSERT INTO pages").WithArgs("id", 1, "layer", "word").WillReturnResult(sqlmock.NewResult(0, 1))
	if err = s.Save(ctx, "id", models.Page{Number: 1, Source: "layer", RawText: "word"}); err != nil {
		t.Fatal(err)
	}
	mock.ExpectQuery("SELECT page_no").WithArgs("id", 1, 1).WillReturnRows(sqlmock.NewRows([]string{"no", "source", "raw", "clean", "done"}).AddRow(1, "layer", "word", "", false))
	pages, err := s.List(ctx, "id", 1, 1)
	if err != nil || len(pages) != 1 || pages[0].RawText != "word" || pages[0].Cleaned {
		t.Fatal(pages, err)
	}
	for _, rows := range []int64{0, 1} {
		mock.ExpectBegin()
		mock.ExpectExec("UPDATE pages").WithArgs("id", 1, "word").WillReturnResult(sqlmock.NewResult(0, rows))
		if rows == 0 {
			mock.ExpectRollback()
		} else {
			mock.ExpectCommit()
		}
		err = s.Finish(ctx, "id", map[int32]string{1: "word"})
		if (err == nil) != (rows == 1) {
			t.Fatal(rows, err)
		}
	}
	mock.ExpectBegin()
	mock.ExpectExec("UPDATE pages").WillReturnError(errors.New("disk full"))
	mock.ExpectRollback()
	if err = s.Finish(ctx, "id", map[int32]string{1: "word"}); err == nil {
		t.Fatal("expected write error")
	}
	if err = mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
func TestRedisFinalPages(t *testing.T) {
	server := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: server.Addr()})
	defer client.Close()
	ctx := context.Background()
	c := Cache{client}
	page := models.Page{Number: 3, CleanText: "книга", Cleaned: true}
	if c.Get(ctx, "id", 3) != nil {
		t.Fatal("unexpected hit")
	}
	c.Put(ctx, "id", page)
	hit := c.Get(ctx, "id", 3)
	if hit == nil || hit.CleanText != page.CleanText {
		t.Fatal(hit)
	}
	server.FastForward(11 * time.Minute)
	if c.Get(ctx, "id", 3) != nil {
		t.Fatal("entry outlived TTL")
	}
	server.Set("doc:page:id:3", "legacy cache value")
	if c.Get(ctx, "id", 3) != nil {
		t.Fatal("bad cache entry")
	}
}
