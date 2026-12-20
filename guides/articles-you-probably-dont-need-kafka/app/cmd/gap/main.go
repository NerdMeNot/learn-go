// gap shows an event that a reader with a bookmark never sees. Two signups and one
// reader, each step in a fixed order, against the real database.
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/jackc/pgx/v5"

	"signups/kit"
)

var ctx = context.Background()

func must[T any](v T, err error) T {
	if err != nil {
		log.Fatal(err)
	}
	return v
}

func main() {
	db := kit.DB()
	must(db.Exec(ctx, `DROP TABLE IF EXISTS events`))
	must(db.Exec(ctx, `CREATE TABLE events (id bigserial PRIMARY KEY, email text)`))

	bookmark := int64(0)
	read := func() {
		rows := must(db.Query(ctx, `SELECT id, email FROM events WHERE id > $1 ORDER BY id`, bookmark))
		type event struct {
			ID    int64
			Email string
		}
		events := must(pgx.CollectRows(rows, pgx.RowToStructByPos[event]))
		fmt.Printf("analytics   anything after %d?\n", bookmark)
		if len(events) == 0 {
			fmt.Println("            nope.")
		}
		for _, e := range events {
			fmt.Printf("            yes: event %d, %s\n", e.ID, e.Email)
			bookmark = e.ID
		}
		fmt.Printf("            bookmark is now %d\n\n", bookmark)
	}
	insert := func(tx pgx.Tx, email string) (id int64) {
		if err := tx.QueryRow(ctx, `INSERT INTO events (email) VALUES ($1) RETURNING id`, email).Scan(&id); err != nil {
			log.Fatal(err)
		}
		return id
	}

	ada := must(db.Begin(ctx))
	id := insert(ada, "ada@example.com")
	fmt.Printf("ada         BEGIN, INSERT. I'm event %d.\n", id)
	fmt.Printf("            (...and now I have some slow things to do before I COMMIT)\n\n")

	grace := must(db.Begin(ctx))
	id = insert(grace, "grace@example.com")
	fmt.Printf("grace       BEGIN, INSERT. I'm event %d.\n", id)
	if err := grace.Commit(ctx); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("            COMMIT.\n\n")

	read()

	if err := ada.Commit(ctx); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("ada         COMMIT. sorry, that took a while.\n\n")

	read()

	var total int
	if err := db.QueryRow(ctx, `SELECT count(*) FROM events`).Scan(&total); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("events in the table: %d\n", total)
}
