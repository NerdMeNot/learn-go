// The books store with sqlc: the SQL in query.sql, the Go in db/ generated from it.
package main

import (
	"context"
	"database/sql"
	_ "embed"
	"errors"
	"fmt"
	"log"

	"books/db"

	_ "modernc.org/sqlite"
)

//go:embed schema.sql
var schema string

func main() {
	log.SetFlags(0)
	ctx := context.Background()
	conn, err := sql.Open("sqlite", "file:books.db")
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()
	if _, err := conn.ExecContext(ctx, schema); err != nil {
		log.Fatal(err)
	}

	q := db.New(conn) // works with a *sql.DB or a *sql.Tx
	for _, p := range []db.CreateBookParams{
		{Title: "The Go Programming Language", Author: "Donovan", Year: 2015, Rating: sql.NullFloat64{Float64: 4.7, Valid: true}},
		{Title: "Concurrency in Go", Author: "Cox-Buday", Year: 2017},
		{Title: "Learning Go", Author: "Bodner", Year: 2024},
	} {
		b, err := q.CreateBook(ctx, p)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("created %+v\n", b)
	}

	b, err := q.GetBook(ctx, 2)
	fmt.Printf("book 2: %+v err=%v\n", b, err)
	_, err = q.GetBook(ctx, 42)
	fmt.Println("book 42:", err, errors.Is(err, sql.ErrNoRows))

	since, err := q.BooksSince(ctx, 2016)
	if err != nil {
		log.Fatal(err)
	}
	for _, b := range since {
		fmt.Printf("since 2016: %d %q\n", b.Year, b.Title)
	}
	counts, err := q.CountByAuthor(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%+v\n", counts)
}
