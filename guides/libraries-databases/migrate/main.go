// The same migrations with golang-migrate: up and down in separate files, run from an
// embedded io/fs source. database/sqlite is its driver on modernc.org/sqlite (no cgo).
package main

import (
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"log"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/sqlite"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	_ "modernc.org/sqlite"
)

//go:embed migrations/*.sql
var embedded embed.FS

func main() {
	log.SetFlags(0)
	src, err := iofs.New(embedded, "migrations")
	if err != nil {
		log.Fatal(err)
	}
	m, err := migrate.NewWithSourceInstance("iofs", src, "sqlite://books.db")
	if err != nil {
		log.Fatal(err)
	}
	defer m.Close()

	fmt.Println("up:", m.Up())
	report(m)

	// Up again: nothing to do, and that is an error value.
	err = m.Up()
	fmt.Println("second up:", err, "| is migrate.ErrNoChange:", errors.Is(err, migrate.ErrNoChange))

	fmt.Println("down one:", m.Steps(-1))
	report(m)
}

func report(m *migrate.Migrate) {
	v, dirty, err := m.Version()
	fmt.Println("version:", v, "dirty:", dirty, "err:", err)

	db, err := sql.Open("sqlite", "file:books.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	var cols []string
	rows, err := db.Query(`SELECT name FROM pragma_table_info('books') ORDER BY cid`)
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var c string
		rows.Scan(&c)
		cols = append(cols, c)
	}
	fmt.Println("columns:", cols)
}
