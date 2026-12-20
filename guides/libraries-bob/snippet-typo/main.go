// The same typo, but through the generated filters.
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
	sqlDB, err := sql.Open("sqlite", "shop.db")
	if err != nil {
		log.Fatal(err)
	}
	defer sqlDB.Close()

	books, err := models.Books.Query(
		models.SelectWhere.Books.Titel.EQ("The Dispossessed"),
	).All(context.Background(), bob.NewDB(sqlDB))
	fmt.Println(books, err)
}
