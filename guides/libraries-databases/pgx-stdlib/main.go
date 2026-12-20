// The same queries through database/sql, with pgx as the driver ("pgx" from pgx/v5/stdlib).
// The image has no PostgreSQL server, so the run shows only the connection error.
package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"

	"github.com/jackc/pgx/v5"
	_ "github.com/jackc/pgx/v5/stdlib" // registers the driver as "pgx"
)

func main() {
	log.SetFlags(0)
	ctx := context.Background()
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		url = "postgres://app:secret@localhost:5432/books"
	}
	db, err := sql.Open("pgx", url)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	if err := db.PingContext(ctx); err != nil {
		log.Fatal("ping: ", err)
	}

	// PostgreSQL numbers its placeholders: $1, $2, ...
	var title string
	err = db.QueryRowContext(ctx, `SELECT title FROM books WHERE id = $1`, 1).Scan(&title)
	fmt.Println(title, err)

	// The pgx connection under a database/sql one, for COPY, LISTEN/NOTIFY and the like.
	conn, err := db.Conn(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()
	err = conn.Raw(func(driverConn any) error {
		pc := driverConn.(interface{ Conn() *pgx.Conn }).Conn()
		n, err := pc.CopyFrom(ctx, pgx.Identifier{"books"}, []string{"title", "author", "year"},
			pgx.CopyFromRows([][]any{{"Concurrency in Go", "Cox-Buday", 2017}}))
		fmt.Println("copied", n)
		return err
	})
	if err != nil {
		log.Fatal(err)
	}
}
