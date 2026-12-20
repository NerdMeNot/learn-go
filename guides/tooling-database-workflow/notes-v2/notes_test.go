package main

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/pressly/goose/v3"

	"example.com/notes/db/migrations"
	"example.com/notes/internal/store"
)

// newDB returns a fresh database in a temporary folder, migrated to the newest version.
// t.TempDir removes the folder when the test ends.
func newDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := open(t.Context(), filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func TestCreateAndMarkDone(t *testing.T) {
	ctx := t.Context()
	q := store.New(newDB(t))

	a, err := q.CreateNote(ctx, store.CreateNoteParams{Title: "buy milk"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := q.CreateNote(ctx, store.CreateNoteParams{Title: "write tests", Body: "for the store"}); err != nil {
		t.Fatal(err)
	}
	if a.DoneAt.Valid || a.CreatedAt.IsZero() {
		t.Errorf("new note = %+v, want not done and a creation time", a)
	}

	n, err := q.MarkDone(ctx, a.ID)
	if err != nil || n != 1 {
		t.Fatalf("MarkDone(%d) = %d, %v; want 1 row", a.ID, n, err)
	}
	open, err := q.ListOpen(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(open) != 1 || open[0].Title != "write tests" {
		t.Errorf("ListOpen = %+v, want only \"write tests\"", open)
	}
}

func TestMarkDoneTwice(t *testing.T) {
	ctx := t.Context()
	q := store.New(newDB(t))
	a, err := q.CreateNote(ctx, store.CreateNoteParams{Title: "buy milk"})
	if err != nil {
		t.Fatal(err)
	}
	if n, err := q.MarkDone(ctx, a.ID); err != nil || n != 1 {
		t.Fatalf("first MarkDone = %d, %v; want 1 row", n, err)
	}
	if n, err := q.MarkDone(ctx, a.ID); err != nil || n != 0 {
		t.Errorf("second MarkDone = %d, %v; want 0 rows", n, err)
	}
	got, err := q.GetNote(ctx, a.ID)
	if err != nil || !got.DoneAt.Valid {
		t.Errorf("GetNote = %+v, %v; want a done time", got, err)
	}
}

func TestMarkDoneMissing(t *testing.T) {
	q := store.New(newDB(t))
	n, err := q.MarkDone(t.Context(), 42)
	if err != nil || n != 0 {
		t.Errorf("MarkDone(42) = %d, %v; want 0 rows", n, err)
	}
}

// Every migration's Down must undo its Up: migrate down to nothing, then up again.
func TestMigrationsRoundTrip(t *testing.T) {
	ctx := context.Background()
	db := newDB(t)
	p, err := goose.NewProvider(goose.DialectSQLite3, db, migrations.FS)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := p.DownTo(ctx, 0); err != nil {
		t.Fatalf("down: %v", err)
	}
	if _, err := p.Up(ctx); err != nil {
		t.Fatalf("up again: %v", err)
	}
}
