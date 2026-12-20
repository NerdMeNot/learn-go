// lib/pq, the older pure-Go PostgreSQL driver for database/sql (driver name "postgres").
// The image has no PostgreSQL server, so the run shows only the connection error.
package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/lib/pq"
)

func main() {
	log.SetFlags(0)
	ctx := context.Background()
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		url = "postgres://app:secret@localhost:5432/books"
	}
	db, err := sql.Open("postgres", url)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	if err := db.PingContext(ctx); err != nil {
		log.Fatal("ping: ", err)
	}
	var title string
	err = db.QueryRowContext(ctx, `SELECT title FROM books WHERE id = $1`, 1).Scan(&title)
	fmt.Println(title, err)
}
