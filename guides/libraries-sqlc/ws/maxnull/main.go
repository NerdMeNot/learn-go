// The biggest order for a customer who has some, and for one who has none yet.
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/jackc/pgx/v5"

	"example.com/maxnull/db"
)

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func main() {
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, os.Getenv("DATABASE_URL"))
	must(err)
	defer conn.Close(ctx)

	// A transaction that is never committed, so the program leaves nothing behind.
	tx, err := conn.Begin(ctx)
	must(err)
	defer tx.Rollback(ctx)
	_, err = tx.Exec(ctx, `CREATE TABLE orders (
		id          bigint  GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
		customer    text    NOT NULL,
		total_cents integer NOT NULL)`)
	must(err)
	q := db.New(conn).WithTx(tx)

	must(q.AddOrder(ctx, db.AddOrderParams{Customer: "ada", TotalCents: 1250}))
	must(q.AddOrder(ctx, db.AddOrderParams{Customer: "ada", TotalCents: 4800}))

	for _, who := range []string{"ada", "grace"} {
		cents, err := q.BiggestOrder(ctx, who)
		if err != nil {
			fmt.Printf("%-6s error: %v\n", who, err)
			continue
		}
		fmt.Printf("%-6s %d\n", who, cents)
	}
}
