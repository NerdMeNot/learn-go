package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	_ "modernc.org/sqlite"

	"example.com/app/ent"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	ctx := context.Background()

	db, err := sql.Open("sqlite", "file:missing?mode=memory&cache=shared&_pragma=foreign_keys(1)")
	if err != nil {
		return err
	}
	client := ent.NewClient(ent.Driver(entsql.OpenDB(dialect.SQLite, db)))
	defer client.Close()
	if err := client.Schema.Create(ctx); err != nil {
		return err
	}

	// No SetAge. It builds, vet is happy, and the schema says age is required.
	_, err = client.User.Create().SetName("Dana").SetEmail("dana@example.com").Save(ctx)
	fmt.Println("no age:", err)
	fmt.Println("is a validation error:", ent.IsValidationError(err))

	n, err := client.User.Query().Count(ctx)
	if err != nil {
		return err
	}
	fmt.Println("users in the table:", n)
	return nil
}
