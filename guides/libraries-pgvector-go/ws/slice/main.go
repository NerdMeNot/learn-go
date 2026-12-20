package main

import (
	"context"
	"fmt"
	"log"

	"github.com/jackc/pgx/v5"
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
	if err := pgxvec.RegisterTypes(ctx, conn); err != nil {
		log.Fatal(err)
	}
	if _, err := conn.Exec(ctx, "DROP TABLE IF EXISTS items"); err != nil {
		log.Fatal(err)
	}
	if _, err := conn.Exec(ctx, "CREATE TABLE items (id serial PRIMARY KEY, embedding vector(3))"); err != nil {
		log.Fatal(err)
	}

	embedding := []float32{1, 2, 3} // what an embeddings API client hands you
	_, err = conn.Exec(ctx, "INSERT INTO items (embedding) VALUES ($1)", embedding)
	fmt.Println("[]float32:", err)
}
