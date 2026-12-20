// Rows that are never closed keep their connection. With a pool of one, the next query waits.
package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"time"

	_ "modernc.org/sqlite"
)

func main() {
	db, err := sql.Open("sqlite", "file:books.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1) // a small pool shows it at once; a big one fills up under load

	ctx := context.Background()
	if _, err := db.ExecContext(ctx, `CREATE TABLE books (id INTEGER PRIMARY KEY, title TEXT);
		INSERT INTO books (title) VALUES ('Learning Go'), ('Concurrency in Go')`); err != nil {
		log.Fatal(err)
	}

	// One context for both calls, as in a request handler. When it ends, database/sql
	// closes rows left open, so the timeout is also what ends the wait below.
	ctx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	for i := 1; i <= 2; i++ {
		fmt.Printf("call %d: connections in use before: %d\n", i, db.Stats().InUse)
		start := time.Now()
		title, err := firstTitle(ctx, db)
		fmt.Printf("call %d: %q, err=%v, waited about %.0fs\n", i, title, err, time.Since(start).Seconds())
	}

	// A new context: the leaked rows of call 1 were closed when the old one ended.
	ctx3, cancel3 := context.WithTimeout(context.Background(), time.Second)
	defer cancel3()
	title, err := firstTitle(ctx3, db)
	fmt.Printf("call 3, new context: %q, err=%v\n", title, err)
}

// firstTitle returns after the first row without closing rows.
func firstTitle(ctx context.Context, db *sql.DB) (string, error) {
	rows, err := db.QueryContext(ctx, `SELECT title FROM books ORDER BY id`)
	if err != nil {
		return "", err
	}
	// Missing: defer rows.Close()
	if rows.Next() {
		var title string
		err := rows.Scan(&title)
		return title, err
	}
	return "", rows.Err()
}
