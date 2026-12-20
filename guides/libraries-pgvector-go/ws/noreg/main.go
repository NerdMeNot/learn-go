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
	if _, err := conn.Exec(ctx, "CREATE EXTENSION IF NOT EXISTS vector"); err != nil {
		log.Fatal(err)
	}
	// Nothing here calls pgxvec.RegisterTypes.

	if _, err := conn.Exec(ctx, "DROP TABLE IF EXISTS items"); err != nil {
		log.Fatal(err)
	}
	if _, err := conn.Exec(ctx, "CREATE TABLE items (id serial PRIMARY KEY, embedding vector(3))"); err != nil {
		log.Fatal(err)
	}

	_, err = conn.Exec(ctx, "INSERT INTO items (embedding) VALUES ($1)", pgvector.NewVector([]float32{1, 2, 3}))
	fmt.Println("insert:", err)

	var v pgvector.Vector
	err = conn.QueryRow(ctx, "SELECT embedding FROM items").Scan(&v)
	fmt.Println("select:", err, v.Slice())

	rows := pgx.CopyFromRows([][]any{{pgvector.NewVector([]float32{4, 5, 6})}})
	n, err := conn.CopyFrom(ctx, pgx.Identifier{"items"}, []string{"embedding"}, rows)
	fmt.Println("copy:  ", n, "rows,", err)

	if err := pgxvec.RegisterTypes(ctx, conn); err != nil {
		log.Fatal(err)
	}
	fmt.Println("RegisterTypes called")
	rows = pgx.CopyFromRows([][]any{{pgvector.NewVector([]float32{4, 5, 6})}})
	n, err = conn.CopyFrom(ctx, pgx.Identifier{"items"}, []string{"embedding"}, rows)
	fmt.Println("copy:  ", n, "rows,", err)
}
