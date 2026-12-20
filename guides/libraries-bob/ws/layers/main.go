// Bob's lowest layer: the query builder knows nothing about your tables, so a typo is found by the database.
package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"

	"github.com/stephenafamo/bob"
	"github.com/stephenafamo/bob/dialect/sqlite"
	"github.com/stephenafamo/bob/dialect/sqlite/im"
	"github.com/stephenafamo/bob/dialect/sqlite/sm"
	"github.com/stephenafamo/scan"
	_ "modernc.org/sqlite"
)

type row struct {
	ID    int64  `db:"id"`
	Title string `db:"title"`
}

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

	insert := sqlite.Insert(
		im.Into("books", "author_id", "title"),
		im.Values(sqlite.Arg(1), sqlite.Arg("The Left Hand of Darkness")),
	)
	if _, err := bob.Exec(ctx, db, insert); err != nil {
		return err
	}

	good := sqlite.Select(
		sm.Columns("id", "title"),
		sm.From("books"),
		sm.Where(sqlite.Quote("in_print").EQ(sqlite.Arg(true))),
	)
	text, args, err := good.Build(ctx)
	if err != nil {
		return err
	}
	fmt.Println(text, args)
	rows, err := bob.All(ctx, db, good, scan.StructMapper[row]())
	fmt.Println(rows, err)

	typo := sqlite.Select(sm.Columns("id", "titel"), sm.From("books"))
	rows, err = bob.All(ctx, db, typo, scan.StructMapper[row]())
	fmt.Println(rows, err)
	return nil
}
