package main

import (
	"context"
	"fmt"
	"log"
	"math/rand"

	"github.com/jackc/pgx/v5"
	"github.com/pgvector/pgvector-go"
	pgxvec "github.com/pgvector/pgvector-go/pgx"
)

const (
	dsn = "postgres://root@/root?host=/var/run/postgresql"
	dim = 3072
)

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

	var ext string
	if err := conn.QueryRow(ctx, "SELECT extversion FROM pg_extension WHERE extname = 'vector'").Scan(&ext); err != nil {
		log.Fatal(err)
	}
	fmt.Println("pgvector", ext, "with", dim, "numbers per embedding")

	// The same 3072 numbers, stored two ways.
	rng := rand.New(rand.NewSource(1))
	var nums []float32
	for i := 0; i < dim; i++ {
		nums = append(nums, rng.Float32())
	}

	fmt.Println("\nvector(3072):")
	try(ctx, conn, "CREATE TABLE big (id serial PRIMARY KEY, embedding vector(3072))")
	try(ctx, conn, "INSERT INTO big (embedding) VALUES ($1)", pgvector.NewVector(nums))
	try(ctx, conn, "CREATE INDEX ON big USING hnsw (embedding vector_cosine_ops)")

	fmt.Println("\nhalfvec(3072):")
	try(ctx, conn, "CREATE TABLE half (id serial PRIMARY KEY, embedding halfvec(3072))")
	try(ctx, conn, "INSERT INTO half (embedding) VALUES ($1)", pgvector.NewHalfVector(nums))
	try(ctx, conn, "CREATE INDEX ON half USING hnsw (embedding halfvec_cosine_ops)")

	var back pgvector.HalfVector
	if err := conn.QueryRow(ctx, "SELECT embedding FROM half").Scan(&back); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("\nsent %v\n  got %v\n", nums[:3], back.Slice()[:3])
}

func try(ctx context.Context, conn *pgx.Conn, sql string, args ...any) {
	_, err := conn.Exec(ctx, sql, args...)
	short := sql
	if len(short) > 62 {
		short = short[:62] + "..."
	}
	if err != nil {
		fmt.Printf("  %-66s FAILED: %v\n", short, err)
		return
	}
	fmt.Printf("  %-66s ok\n", short)
}
