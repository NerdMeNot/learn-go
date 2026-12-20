// A NULL column scanned into a plain string is an error at run time, on that row only.
package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"

	_ "modernc.org/sqlite"
)

func main() {
	ctx := context.Background()
	db, err := sql.Open("sqlite", "file:books.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	if _, err := db.ExecContext(ctx, `CREATE TABLE books (id INTEGER PRIMARY KEY, title TEXT, subtitle TEXT);
		INSERT INTO books (title, subtitle) VALUES
			('Learning Go', 'An Idiomatic Approach'), ('Concurrency in Go', NULL)`); err != nil {
		log.Fatal(err)
	}

	for id := 1; id <= 2; id++ {
		var title, subtitle string
		err := db.QueryRowContext(ctx, `SELECT title, subtitle FROM books WHERE id = ?`, id).
			Scan(&title, &subtitle)
		fmt.Printf("string     id=%d: %q %q err=%v\n", id, title, subtitle, err)

		var sub sql.Null[string] // or *string, or sql.NullString
		err = db.QueryRowContext(ctx, `SELECT title, subtitle FROM books WHERE id = ?`, id).
			Scan(&title, &sub)
		fmt.Printf("sql.Null   id=%d: %q %+v err=%v\n", id, title, sub, err)
	}
}
