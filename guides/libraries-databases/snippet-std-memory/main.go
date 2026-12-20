// ":memory:" is a new, empty database for every connection, and *sql.DB is a pool.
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
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if _, err := db.ExecContext(ctx, `CREATE TABLE books (id INTEGER PRIMARY KEY, title TEXT)`); err != nil {
		log.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO books (title) VALUES ('Learning Go')`); err != nil {
		log.Fatal(err)
	}

	// A transaction holds its connection until it ends, so the query below needs another one.
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		log.Fatal(err)
	}
	defer tx.Rollback()

	var n int
	err = db.QueryRowContext(ctx, `SELECT count(*) FROM books`).Scan(&n)
	fmt.Println("count:", n, "err:", err)
	fmt.Println("open connections:", db.Stats().OpenConnections)
}
