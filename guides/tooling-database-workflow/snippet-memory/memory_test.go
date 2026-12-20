package main

import (
	"testing"

	"example.com/notes/internal/store"
)

// ":memory:" looks like the quickest test database, but every connection SQLite opens
// gets its own empty in-memory database, and *sql.DB is a pool of connections.
func TestMemory(t *testing.T) {
	ctx := t.Context()
	db, err := open(ctx, ":memory:") // migrated on the pool's first connection
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	// Hold that connection, as a transaction or a slow query in another goroutine would.
	conn, err := db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()

	// The pool opens a second connection for this query: a new, empty database.
	if _, err := store.New(db).ListNotes(ctx); err != nil {
		t.Fatal(err)
	}
}
