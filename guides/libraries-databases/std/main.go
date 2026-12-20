// The books store with nothing but database/sql and a driver: modernc.org/sqlite, a
// SQLite compiled to Go, so the database runs inside this program.
package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"

	_ "modernc.org/sqlite" // registers the driver as "sqlite"
)

type Book struct {
	ID     int64
	Title  string
	Author string
	Year   int
	Rating sql.NullFloat64 // the column allows NULL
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
	db, err := sql.Open("sqlite", "file:books.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	// sql.Open checks only the arguments; PingContext opens a real connection.
	if err := db.PingContext(ctx); err != nil {
		log.Fatal(err)
	}

	if _, err := db.ExecContext(ctx, schema); err != nil {
		log.Fatal(err)
	}

	// Three inserts in one transaction: all of them or none.
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		log.Fatal(err)
	}
	defer tx.Rollback() // a no-op once Commit has succeeded
	for _, b := range []Book{
		{Title: "The Go Programming Language", Author: "Donovan", Year: 2015, Rating: sql.NullFloat64{Float64: 4.7, Valid: true}},
		{Title: "Concurrency in Go", Author: "Cox-Buday", Year: 2017},
		{Title: "Learning Go", Author: "Bodner", Year: 2024, Rating: sql.NullFloat64{Float64: 4.6, Valid: true}},
	} {
		res, err := tx.ExecContext(ctx,
			`INSERT INTO books (title, author, year, rating) VALUES (?, ?, ?, ?)`,
			b.Title, b.Author, b.Year, b.Rating)
		if err != nil {
			log.Fatal(err)
		}
		id, _ := res.LastInsertId()
		fmt.Println("inserted", id, b.Title)
	}
	if err := tx.Commit(); err != nil {
		log.Fatal(err)
	}

	b, err := bookByID(ctx, db, 2)
	fmt.Printf("book 2: %+v, err=%v\n", b, err)
	_, err = bookByID(ctx, db, 42)
	fmt.Println("book 42: err =", err, "| is sql.ErrNoRows:", errors.Is(err, sql.ErrNoRows))

	books, err := booksSince(ctx, db, 2016)
	if err != nil {
		log.Fatal(err)
	}
	for _, b := range books {
		fmt.Printf("since 2016: %d %q rating=%v\n", b.Year, b.Title, b.Rating)
	}
}

func bookByID(ctx context.Context, db *sql.DB, id int64) (Book, error) {
	var b Book
	err := db.QueryRowContext(ctx,
		`SELECT id, title, author, year, rating FROM books WHERE id = ?`, id).
		Scan(&b.ID, &b.Title, &b.Author, &b.Year, &b.Rating)
	return b, err
}

func booksSince(ctx context.Context, db *sql.DB, year int) ([]Book, error) {
	rows, err := db.QueryContext(ctx,
		`SELECT id, title, author, year, rating FROM books WHERE year >= ? ORDER BY year`, year)
	if err != nil {
		return nil, err
	}
	defer rows.Close() // gives the connection back to the pool
	var books []Book
	for rows.Next() {
		var b Book
		if err := rows.Scan(&b.ID, &b.Title, &b.Author, &b.Year, &b.Rating); err != nil {
			return nil, err
		}
		books = append(books, b)
	}
	return books, rows.Err() // an error that ended the loop early
}
