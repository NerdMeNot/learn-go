// The books store on PostgreSQL with pgx's own interface and its connection pool.
// The runner image has no PostgreSQL server: this program builds and is vetted against the
// real pgx API, and its run shows only the connection error.
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Book struct {
	ID     int64
	Title  string
	Author string
	Year   int
	Rating *float64 // NULL becomes nil
}

func main() {
	log.SetFlags(0)
	ctx := context.Background()
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		url = "postgres://app:secret@localhost:5432/books"
	}
	pool, err := pgxpool.New(ctx, url) // parses the URL; connects lazily
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()
	if err := pool.Ping(ctx); err != nil {
		log.Fatal("ping: ", err)
	}

	if _, err := pool.Exec(ctx, `CREATE TABLE IF NOT EXISTS books (
		id     bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
		title  text    NOT NULL,
		author text    NOT NULL,
		year   integer NOT NULL,
		rating double precision)`); err != nil {
		log.Fatal(err)
	}

	// pgx.BeginFunc commits if the function returns nil and rolls back otherwise.
	err = pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		var id int64
		return tx.QueryRow(ctx,
			`INSERT INTO books (title, author, year) VALUES ($1, $2, $3) RETURNING id`,
			"Learning Go", "Bodner", 2024).Scan(&id)
	})
	if err != nil {
		log.Fatal(err)
	}

	rows, _ := pool.Query(ctx, `SELECT id, title, author, year, rating FROM books WHERE year >= $1`, 2016)
	books, err := pgx.CollectRows(rows, pgx.RowToStructByName[Book]) // closes rows
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(books)

	var b Book
	err = pool.QueryRow(ctx, `SELECT id, title, author, year, rating FROM books WHERE id = $1`, 42).
		Scan(&b.ID, &b.Title, &b.Author, &b.Year, &b.Rating)
	fmt.Println("book 42:", err, errors.Is(err, pgx.ErrNoRows))
}
