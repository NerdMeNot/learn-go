// OrderBy, Where("...") and Suffix take SQL text, not values. Input placed there is SQL.
package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"

	sq "github.com/Masterminds/squirrel"
	_ "modernc.org/sqlite"
)

func main() {
	log.SetFlags(0)
	ctx := context.Background()
	db, err := sql.Open("sqlite", "file:books.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	if _, err := db.ExecContext(ctx, `CREATE TABLE books (id INTEGER PRIMARY KEY, title TEXT, year INTEGER);
		INSERT INTO books (title, year) VALUES ('Learning Go', 2024), ('Concurrency in Go', 2017);
		CREATE TABLE users (name TEXT, password_hash TEXT);
		INSERT INTO users VALUES ('admin', 'x9f3')`); err != nil {
		log.Fatal(err)
	}

	// ?sort=... from a request, passed straight to OrderBy. The second and third ask a
	// question about another table, and the order of the rows is the answer.
	for _, sort := range []string{
		"year",
		"(SELECT CASE WHEN substr(password_hash, 1, 1) = 'a' THEN year ELSE -year END FROM users)",
		"(SELECT CASE WHEN substr(password_hash, 1, 1) = 'x' THEN year ELSE -year END FROM users)",
	} {
		q := sq.Select("title", "year").From("books").Where(sq.Eq{"year": []int{2017, 2024}}).OrderBy(sort)
		text, args, _ := q.ToSql()
		fmt.Println(text, args)
		rows, err := q.RunWith(db).QueryContext(ctx)
		if err != nil {
			log.Fatal(err)
		}
		for rows.Next() {
			var title string
			var year int
			if err := rows.Scan(&title, &year); err != nil {
				log.Fatal(err)
			}
			fmt.Printf("  %q %d\n", title, year)
		}
		rows.Close()
	}

	// The fix: map the input to column names you wrote.
	columns := map[string]string{"year": "year", "title": "title"}
	sort, ok := columns["(SELECT ...)"]
	fmt.Printf("allow-listed: %q %v\n", sort, ok)
}
