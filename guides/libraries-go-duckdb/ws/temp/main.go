package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"

	_ "github.com/duckdb/duckdb-go/v2"
)

func main() {
	// An empty name means an in-memory database.
	db, err := sql.Open("duckdb", "")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	ctx := context.Background()
	// database/sql keeps a pool of connections. Here we ask for two at once,
	// which is what happens when two requests are in flight together.
	one, err := db.Conn(ctx)
	if err != nil {
		log.Fatal(err)
	}
	two, err := db.Conn(ctx)
	if err != nil {
		log.Fatal(err)
	}

	one.ExecContext(ctx, `CREATE TABLE notes(id INTEGER)`)
	one.ExecContext(ctx, `INSERT INTO notes VALUES (1), (2)`)
	one.ExecContext(ctx, `CREATE TEMP TABLE scratch(id INTEGER)`)

	var n int
	err = two.QueryRowContext(ctx, `SELECT count(*) FROM notes`).Scan(&n)
	fmt.Println("regular table, other connection:", n, err)

	_, err = two.ExecContext(ctx, `INSERT INTO scratch VALUES (1)`)
	fmt.Println("temp table, other connection:", err)
}
