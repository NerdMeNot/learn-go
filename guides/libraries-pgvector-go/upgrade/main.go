package main

import (
	"context"
	"fmt"
	"log"

	"github.com/jackc/pgx/v5"
	"github.com/pgvector/pgvector-go"
	pgxvec "github.com/pgvector/pgvector-go/pgx"
)

func main() {
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, "postgres://root@/root?host=/var/run/postgresql")
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close(ctx)
	if err := pgxvec.RegisterTypes(ctx, conn); err != nil {
		log.Fatal(err)
	}
	fmt.Println(pgvector.NewVector([]float32{1, 2, 3}))
}
