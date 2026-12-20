// Migrations with goose, embedded in the program and run against SQLite on start-up.
// The same program can run them from the goose command instead (goose -dir migrations up).
package main

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"log"

	"github.com/pressly/goose/v3"
	_ "modernc.org/sqlite"
)

//go:embed migrations/*.sql
var embedded embed.FS

func main() {
	log.SetFlags(0)
	ctx := context.Background()
	db, err := sql.Open("sqlite", "file:books.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	migrations, err := fs.Sub(embedded, "migrations")
	if err != nil {
		log.Fatal(err)
	}
	p, err := goose.NewProvider(goose.DialectSQLite3, db, migrations)
	if err != nil {
		log.Fatal(err)
	}

	results, err := p.Up(ctx)
	var partial *goose.PartialError
	if errors.As(err, &partial) { // some applied, then one failed
		results = append(partial.Applied, partial.Failed)
	}
	for _, r := range results {
		fmt.Printf("up   %s ok=%v\n", r.Source.Path, r.Error == nil)
	}
	if err != nil {
		fmt.Println("error:", err)
	}
	report(ctx, p, db)

	// Up again has nothing to do.
	results, err = p.Up(ctx)
	fmt.Println("second up:", len(results), "migrations, err:", err)

	// Down undoes the newest applied migration.
	if r, err := p.Down(ctx); err == nil {
		fmt.Printf("down %s\n", r.Source.Path)
	}
	report(ctx, p, db)
}

func report(ctx context.Context, p *goose.Provider, db *sql.DB) {
	v, _ := p.GetDBVersion(ctx)
	var cols []string
	rows, err := db.QueryContext(ctx, `SELECT name FROM pragma_table_info('books') ORDER BY cid`)
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var c string
		rows.Scan(&c)
		cols = append(cols, c)
	}
	fmt.Println("version:", v, "columns:", cols)
}
