package repository

import (
	"path/filepath"
	"signup/model"
	"testing"
)

func newRepo(t *testing.T) UserRepository {
	// a real SQLite database, in a folder Go deletes when the test ends
	repo, err := NewSQLite(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	return repo
}

func TestCreateThenGet(t *testing.T) {
	repo := newRepo(t)
	id, err := repo.Create(t.Context(), model.User{Email: "ada@example.com", Phone: "555-0142"})
	if err != nil {
		t.Fatal(err)
	}
	u, err := repo.Get(t.Context(), id)
	if err != nil {
		t.Fatal(err)
	}
	if u.Phone != "555-0142" {
		t.Fatalf("saved phone %q, got back %q", "555-0142", u.Phone)
	}
}

func TestCreateEmailTaken(t *testing.T) {
	repo := newRepo(t)
	if _, err := repo.Create(t.Context(), model.User{Email: "ada@example.com"}); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.Create(t.Context(), model.User{Email: "ada@example.com"}); err == nil {
		t.Fatal("the same email signed up twice")
	}
}
