// The books store with sqlx: database/sql plus scanning into structs by column name,
// named parameters and IN-list expansion. The SQL is still yours.
package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"

	"github.com/jmoiron/sqlx"
	_ "modernc.org/sqlite"
)

type Book struct {
	ID     int64    `db:"id"`
	Title  string   `db:"title"`
	Author string   `db:"author"`
	Year   int      `db:"year"`
	Rating *float64 `db:"rating"`
}

const schema = `CREATE TABLE books (
	id     INTEGER PRIMARY KEY,
	title  TEXT    NOT NULL,
	author TEXT    NOT NULL,
	year   INTEGER NOT NULL,
	rating REAL
)`

func main() {
	log.SetFlags(0)
	ctx := context.Background()
	db, err := sqlx.Connect("sqlite", "file:books.db") // Open + Ping
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	db.MustExecContext(ctx, schema)

	r := 4.7
	books := []Book{
		{Title: "The Go Programming Language", Author: "Donovan", Year: 2015, Rating: &r},
		{Title: "Concurrency in Go", Author: "Cox-Buday", Year: 2017},
		{Title: "Learning Go", Author: "Bodner", Year: 2024},
	}
	// :name takes the field with that db tag; a slice becomes one multi-row INSERT.
	if _, err := db.NamedExecContext(ctx,
		`INSERT INTO books (title, author, year, rating) VALUES (:title, :author, :year, :rating)`,
		books); err != nil {
		log.Fatal(err)
	}

	var b Book
	err = db.GetContext(ctx, &b, `SELECT * FROM books WHERE id = ?`, 2)
	fmt.Printf("book 2: %+v err=%v\n", b, err)
	err = db.GetContext(ctx, &b, `SELECT * FROM books WHERE id = ?`, 42)
	fmt.Println("book 42:", err, errors.Is(err, sql.ErrNoRows))

	var since []Book
	if err := db.SelectContext(ctx, &since, `SELECT * FROM books WHERE year >= ? ORDER BY year`, 2016); err != nil {
		log.Fatal(err)
	}
	for _, b := range since {
		fmt.Printf("since 2016: %d %q\n", b.Year, b.Title)
	}

	// sqlx.In turns one ? into as many as the slice has; Rebind fixes the placeholder style.
	q, args, err := sqlx.In(`SELECT title FROM books WHERE author IN (?) ORDER BY title`, []string{"Bodner", "Donovan"})
	if err != nil {
		log.Fatal(err)
	}
	q = db.Rebind(q)
	fmt.Println(q, args)
	var titles []string
	if err := db.SelectContext(ctx, &titles, q, args...); err != nil {
		log.Fatal(err)
	}
	fmt.Println(titles)
}
