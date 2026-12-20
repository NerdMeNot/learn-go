// Insert several rows in one statement when the rows set different columns.
package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"

	"github.com/aarondl/opt/omit"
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
	db := bob.NewDB(sqlDB)

	ursula, err := models.Authors.Insert(&models.AuthorSetter{
		Name:  omit.From("Ursula"),
		Email: omit.From("ursula@example.com"),
	}).One(ctx, db)
	if err != nil {
		return err
	}
	id := ursula.ID

	// Case 1: the first row leaves InPrint alone, the second says false.
	q := models.Books.Insert(
		&models.BookSetter{AuthorID: omit.From(id), Title: omit.From("Always Coming Home")},
		&models.BookSetter{AuthorID: omit.From(id), Title: omit.From("Malafrena"), InPrint: omit.From(false)},
	)
	text, args, err := q.Build(ctx)
	if err != nil {
		return err
	}
	fmt.Println(text, args)
	if _, err := q.All(ctx, db); err != nil {
		return err
	}
	books, err := models.Books.Query().All(ctx, db)
	if err != nil {
		return err
	}
	for _, b := range books {
		fmt.Printf("%-20s in print: %t\n", b.Title, b.InPrint)
	}

	// Case 2: the same two rows the other way round.
	_, err = models.Books.Insert(
		&models.BookSetter{AuthorID: omit.From(id), Title: omit.From("Rocannon's World"), InPrint: omit.From(false)},
		&models.BookSetter{AuthorID: omit.From(id), Title: omit.From("Planet of Exile")},
	).All(ctx, db)
	fmt.Println("error:", err)
	return nil
}
