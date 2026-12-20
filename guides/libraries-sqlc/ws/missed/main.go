// The column is called enabled now, and query.sql still says active.
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/jackc/pgx/v5"

	"example.com/missed/db"
)

func main() {
	log.SetFlags(0)
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close(ctx)

	n, err := db.New(conn).CountActive(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("active users:", n)
}
