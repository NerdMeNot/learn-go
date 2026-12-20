// Someone renames a column in the database and nobody regenerates the models.
package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"

	"github.com/stephenafamo/bob"
	_ "modernc.org/sqlite"

	"example.com/shop/models"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	ctx := context.Background()
	sqlDB, err := sql.Open("sqlite", "shop.db")
	if err != nil {
		return err
	}
	defer sqlDB.Close()

	// The migration: books.title becomes books.name.
	if _, err := sqlDB.Exec("ALTER TABLE books RENAME COLUMN title TO name"); err != nil {
		return err
	}

	// The models were generated before it.
	_, err = models.Books.Query().All(ctx, bob.NewDB(sqlDB))
	fmt.Println("error:", err)
	return nil
}
