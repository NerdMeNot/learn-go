// squirrel builds SQL strings and their arguments from Go values, for queries whose shape
// depends on input (optional filters, sort orders). It runs them with database/sql.
package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"

	sq "github.com/Masterminds/squirrel"
	_ "modernc.org/sqlite"
)

type Filter struct {
	Author   string // "" means any
	MinYear  int    // 0 means any
	OrderBy  string
	PageSize uint64
}

func query(f Filter) sq.SelectBuilder {
	q := sq.Select("id", "title", "year").From("books")
	if f.Author != "" {
		q = q.Where(sq.Eq{"author": f.Author})
	}
	if f.MinYear > 0 {
		q = q.Where(sq.GtOrEq{"year": f.MinYear})
	}
	if f.OrderBy == "" {
		f.OrderBy = "id"
	}
	return q.OrderBy(f.OrderBy).Limit(f.PageSize)
}

func main() {
	log.SetFlags(0)
	ctx := context.Background()
	db, err := sql.Open("sqlite", "file:books.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	if _, err := db.ExecContext(ctx, `CREATE TABLE books (id INTEGER PRIMARY KEY, title TEXT, author TEXT, year INTEGER)`); err != nil {
		log.Fatal(err)
	}
	ins := sq.Insert("books").Columns("title", "author", "year").
		Values("The Go Programming Language", "Donovan", 2015).
		Values("Concurrency in Go", "Cox-Buday", 2017).
		Values("Learning Go", "Bodner", 2024)
	if _, err := ins.RunWith(db).ExecContext(ctx); err != nil {
		log.Fatal(err)
	}

	for _, f := range []Filter{
		{PageSize: 10},
		{MinYear: 2016, OrderBy: "year DESC", PageSize: 10},
		{Author: "Bodner", MinYear: 2016, PageSize: 1},
	} {
		q := query(f)
		sqlText, args, _ := q.ToSql()
		fmt.Println(sqlText, args)
		rows, err := q.RunWith(db).QueryContext(ctx)
		if err != nil {
			log.Fatal(err)
		}
		for rows.Next() {
			var id, year int
			var title string
			if err := rows.Scan(&id, &title, &year); err != nil {
				log.Fatal(err)
			}
			fmt.Printf("  %d %q %d\n", id, title, year)
		}
		rows.Close()
	}

	// For PostgreSQL the placeholders must be $1, $2: set the format on every builder.
	pg := sq.StatementBuilder.PlaceholderFormat(sq.Dollar)
	sqlText, args, _ := pg.Select("title").From("books").Where(sq.Eq{"author": []string{"Bodner", "Donovan"}}).Where("year > ?", 2016).ToSql()
	fmt.Println(sqlText, args)
}
