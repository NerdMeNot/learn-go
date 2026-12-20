package main

import (
	"context"
	"fmt"
	"log"
	"strings"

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

	// The extension has to exist before the library can find its types.
	if _, err := conn.Exec(ctx, "CREATE EXTENSION IF NOT EXISTS vector"); err != nil {
		log.Fatal(err)
	}
	if err := pgxvec.RegisterTypes(ctx, conn); err != nil {
		log.Fatal(err)
	}

	mustExec(ctx, conn, "DROP TABLE IF EXISTS arrows")
	mustExec(ctx, conn, "CREATE TABLE arrows (id bigserial PRIMARY KEY, name text, embedding vector(2))")

	// Four hand-made two-number "embeddings". Real ones have hundreds of numbers.
	arrows := []struct {
		name string
		v    []float32
	}{
		{"long, same way", []float32{10, 1}},
		{"short, off to one side", []float32{0.5, 0.6}},
		{"huge, halfway round", []float32{20, 20}},
		{"opposite", []float32{-1, 0}},
	}
	for _, a := range arrows {
		mustExec(ctx, conn, "INSERT INTO arrows (name, embedding) VALUES ($1, $2)", a.name, pgvector.NewVector(a.v))
	}

	query := pgvector.NewVector([]float32{1, 0})
	for _, op := range []struct{ sql, what string }{
		{"<->", "straight-line distance"},
		{"<=>", "cosine distance"},
		{"<#>", "negative inner product"},
	} {
		// op comes from the list above, never from a user, so it is safe to put in the SQL.
		sql := fmt.Sprintf("SELECT name, embedding %s $1 FROM arrows ORDER BY embedding %s $1", op.sql, op.sql)
		rows, err := conn.Query(ctx, sql, query)
		if err != nil {
			log.Fatal(err)
		}
		var found []string
		for rows.Next() {
			var name string
			var d float64
			if err := rows.Scan(&name, &d); err != nil {
				log.Fatal(err)
			}
			found = append(found, fmt.Sprintf("%s (%.2f)", name, d))
		}
		if err := rows.Err(); err != nil {
			log.Fatal(err)
		}
		fmt.Printf("%s  %s\n    %s\n", op.sql, op.what, strings.Join(found, ", "))
	}

	// And back out again, as a plain []float32.
	var got pgvector.Vector
	if err := conn.QueryRow(ctx, "SELECT embedding FROM arrows WHERE name = 'opposite'").Scan(&got); err != nil {
		log.Fatal(err)
	}
	fmt.Println("read back:", got.Slice())
}

func mustExec(ctx context.Context, conn *pgx.Conn, sql string, args ...any) {
	if _, err := conn.Exec(ctx, sql, args...); err != nil {
		log.Fatal(err)
	}
}
