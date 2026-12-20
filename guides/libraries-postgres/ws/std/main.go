// The same lookup through database/sql, with pgx as the driver.
package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"os"

	_ "github.com/jackc/pgx/v5/stdlib" // registers the driver as "pgx"
)

func main() {
	log.SetFlags(0)
	ctx := context.Background()

	db, err := sql.Open("pgx", os.Getenv("DATABASE_URL")) // does not connect yet
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	var name string
	err = db.QueryRowContext(ctx, `SELECT name FROM users WHERE email = $1`, "ada@example.com").Scan(&name)
	fmt.Println("ada:", name, err)

	err = db.QueryRowContext(ctx, `SELECT name FROM users WHERE email = $1`, "nobody@example.com").Scan(&name)
	fmt.Println("nobody:", err, errors.Is(err, sql.ErrNoRows))
}
