// A column added to the table, and SELECT * into a struct that does not have it yet.
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/jmoiron/sqlx"
	_ "modernc.org/sqlite"
)

type Book struct {
	ID    int64  `db:"id"`
	Title string `db:"title"`
}

func main() {
	log.SetFlags(0)
	ctx := context.Background()
	db := sqlx.MustConnect("sqlite", "file:books.db")
	defer db.Close()
	db.MustExecContext(ctx, `CREATE TABLE books (id INTEGER PRIMARY KEY, title TEXT NOT NULL);
		INSERT INTO books (title) VALUES ('Learning Go')`)

	var b Book
	err := db.GetContext(ctx, &b, `SELECT * FROM books WHERE id = 1`)
	fmt.Printf("before: %+v err=%v\n", b, err)

	// A migration adds a column. The Go code has not changed.
	db.MustExecContext(ctx, `ALTER TABLE books ADD COLUMN isbn TEXT`)
	err = db.GetContext(ctx, &b, `SELECT * FROM books WHERE id = 1`)
	fmt.Printf("after:  %+v err=%v\n", b, err)

	// Unsafe() ignores columns the struct has no field for.
	err = db.Unsafe().GetContext(ctx, &b, `SELECT * FROM books WHERE id = 1`)
	fmt.Printf("unsafe: %+v err=%v\n", b, err)
}
