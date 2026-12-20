// KeyFor is declared :one. Ada rotated her key last week, and nobody deleted the old row.
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/jackc/pgx/v5"

	"example.com/one/db"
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
	_, err = tx.Exec(ctx, `CREATE TABLE api_keys (
		id    bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
		owner text   NOT NULL,
		key   text   NOT NULL)`)
	must(err)
	q := db.New(conn).WithTx(tx)

	must(q.AddKey(ctx, db.AddKeyParams{Owner: "ada", Key: "key-from-march (revoked)"}))
	must(q.AddKey(ctx, db.AddKeyParams{Owner: "ada", Key: "key-from-december"}))

	n, err := q.CountKeys(ctx, "ada")
	must(err)
	fmt.Println("rows that match:", n)

	key, err := q.KeyFor(ctx, "ada")
	fmt.Printf("KeyFor returned: %q\n", key)
	fmt.Println("and the error:  ", err)
}
