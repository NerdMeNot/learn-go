// Bob over SQLite: insert, query with generated filters, preload a relation, and print the SQL.
package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"

	"github.com/aarondl/opt/omit"
	"github.com/aarondl/opt/omitnull"
	"github.com/stephenafamo/bob"
	"github.com/stephenafamo/bob/dialect/sqlite/sm"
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
	fmt.Println("inserted author", ursula.ID, ursula.Name)

	// Both rows set the same columns, apart from Subtitle. The bulk-insert bite below says why that matters.
	_, err = models.Books.Insert(
		&models.BookSetter{
			AuthorID: omit.From(ursula.ID),
			Title:    omit.From("The Dispossessed"),
			Subtitle: omitnull.From("An Ambiguous Utopia"),
			InPrint:  omit.From(true),
		},
		&models.BookSetter{
			AuthorID: omit.From(ursula.ID),
			Title:    omit.From("The Lathe of Heaven"),
			InPrint:  omit.From(false),
		},
	).All(ctx, db)
	if err != nil {
		return err
	}

	// Books.Columns and SelectWhere.Books exist because Bob read the books table.
	inPrint := models.Books.Query(
		models.SelectWhere.Books.InPrint.EQ(true),
		sm.OrderBy(models.Books.Columns.Title),
	)
	text, args, err := inPrint.Build(ctx)
	if err != nil {
		return err
	}
	fmt.Println(text, args)

	// Preload.Book.Author() joins the author in and fills in b.R.Author.
	books, err := models.Books.Query(
		models.Preload.Book.Author(),
		sm.OrderBy(models.Books.Columns.Title),
	).All(ctx, db)
	if err != nil {
		return err
	}
	for _, b := range books {
		fmt.Printf("%q by %s, subtitle: %s, in print: %t\n",
			b.Title, b.R.Author.Name, b.Subtitle.GetOr("(none)"), b.InPrint)
	}
	return nil
}
