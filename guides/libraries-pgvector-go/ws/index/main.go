package main

import (
	"context"
	"fmt"
	"log"
	"math/rand"
	"regexp"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/pgvector/pgvector-go"
	pgxvec "github.com/pgvector/pgvector-go/pgx"
)

const dsn = "postgres://root@/root?host=/var/run/postgresql"

var costs = regexp.MustCompile(`\s+\(cost=.*\)`)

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

	must(conn.Exec(ctx, "DROP TABLE IF EXISTS docs"))
	must(conn.Exec(ctx, "CREATE TABLE docs (id serial PRIMARY KEY, embedding vector(8))"))
	rng := rand.New(rand.NewSource(1))
	for i := 0; i < 1000; i++ {
		v := make([]float32, 8)
		for j := range v {
			v[j] = rng.Float32()
		}
		must(conn.Exec(ctx, "INSERT INTO docs (embedding) VALUES ($1)", pgvector.NewVector(v)))
	}
	// A planner with a thousand rows would rather read the table, so we forbid that,
	// to see whether the index could be used at all.
	must(conn.Exec(ctx, "SET enable_seqscan = off"))

	query := pgvector.NewVector([]float32{1, 1, 1, 1, 0, 0, 0, 0})

	must(conn.Exec(ctx, "CREATE INDEX docs_l2 ON docs USING hnsw (embedding vector_l2_ops)"))
	fmt.Println("index: hnsw (embedding vector_l2_ops)")
	explain(ctx, conn, "<->", query)
	explain(ctx, conn, "<=>", query)

	must(conn.Exec(ctx, "CREATE INDEX docs_cosine ON docs USING hnsw (embedding vector_cosine_ops)"))
	fmt.Println("\nplus: hnsw (embedding vector_cosine_ops)")
	explain(ctx, conn, "<=>", query)
}

func explain(ctx context.Context, conn *pgx.Conn, op string, query pgvector.Vector) {
	rows, err := conn.Query(ctx, "EXPLAIN SELECT id FROM docs ORDER BY embedding "+op+" $1 LIMIT 5", query)
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var line string
		if err := rows.Scan(&line); err != nil {
			log.Fatal(err)
		}
		if strings.Contains(line, "Scan") {
			plan := strings.TrimSpace(costs.ReplaceAllString(line, ""))
			fmt.Printf("  ORDER BY embedding %s ...   %s\n", op, strings.TrimPrefix(plan, "-> "))
		}
	}
}

func must(_ any, err error) {
	if err != nil {
		log.Fatal(err)
	}
}
