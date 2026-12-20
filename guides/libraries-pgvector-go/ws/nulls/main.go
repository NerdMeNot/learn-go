package main

import (
	"context"
	"fmt"
	"log"

	"github.com/jackc/pgx/v5"
	"github.com/pgvector/pgvector-go"
	pgxvec "github.com/pgvector/pgvector-go/pgx"
)

const dsn = "postgres://root@/root?host=/var/run/postgresql"

func main() {
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close(ctx)
	must(conn.Exec(ctx, "CREATE EXTENSION IF NOT EXISTS vector"))
	if err := pgxvec.RegisterTypes(ctx, conn); err != nil {
		log.Fatal(err)
	}

	// Notes are saved first and embedded later by a background job,
	// so for a while some of them have no embedding.
	must(conn.Exec(ctx, "DROP TABLE IF EXISTS notes"))
	must(conn.Exec(ctx, "CREATE TABLE notes (id serial PRIMARY KEY, body text, embedding vector(3))"))
	must(conn.Exec(ctx, "INSERT INTO notes (body, embedding) VALUES ($1, $2)", "buy oat milk", pgvector.NewVector([]float32{1, 2, 3})))
	must(conn.Exec(ctx, "INSERT INTO notes (body) VALUES ($1)", "call the plumber"))

	fmt.Println("scanning into a pgvector.Vector:")
	rows, err := conn.Query(ctx, "SELECT body, embedding FROM notes ORDER BY id")
	if err != nil {
		log.Fatal(err)
	}
	for rows.Next() {
		var body string
		var emb pgvector.Vector
		if err := rows.Scan(&body, &emb); err != nil {
			fmt.Println("  error:", err)
			break
		}
		fmt.Println(" ", body, emb.Slice())
	}
	rows.Close()

	fmt.Println("scanning into a *pgvector.Vector:")
	rows, err = conn.Query(ctx, "SELECT body, embedding FROM notes ORDER BY id")
	if err != nil {
		log.Fatal(err)
	}
	for rows.Next() {
		var body string
		var emb *pgvector.Vector
		if err := rows.Scan(&body, &emb); err != nil {
			log.Fatal(err)
		}
		if emb == nil {
			fmt.Println(" ", body, "has no embedding yet")
			continue
		}
		fmt.Println(" ", body, emb.Slice())
	}
	rows.Close()
}

func must(_ any, err error) {
	if err != nil {
		log.Fatal(err)
	}
}
