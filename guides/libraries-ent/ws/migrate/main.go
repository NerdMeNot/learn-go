package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"strings"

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

func columns(db *sql.DB) (names []string, err error) {
	rows, err := db.Query(`SELECT name FROM pragma_table_info('users') ORDER BY cid`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		names = append(names, name)
	}
	return names, rows.Err()
}

// logTableCopies prints only the statements that touch the temporary new_users table.
func logTableCopies(args ...any) {
	s := fmt.Sprint(args...)
	if _, query, ok := strings.Cut(s, "query="); ok && strings.Contains(query, "new_users") {
		fmt.Println("  ran:", strings.TrimSpace(query[:strings.Index(query, " args=")]))
	}
}

func run() error {
	ctx := context.Background()

	db, err := sql.Open("sqlite", "file:migrate?mode=memory&cache=shared&_pragma=foreign_keys(1)")
	if err != nil {
		return err
	}
	client := ent.NewClient(ent.Driver(entsql.OpenDB(dialect.SQLite, db)), ent.Debug(), ent.Log(logTableCopies))
	defer client.Close()

	// A users table from an earlier version of the app: no age, an extra nickname, one row.
	for _, stmt := range []string{
		`CREATE TABLE users (id integer PRIMARY KEY AUTOINCREMENT, name text NOT NULL, email text NOT NULL UNIQUE, nickname text)`,
		`INSERT INTO users (name, email, nickname) VALUES ('Alice', 'alice@example.com', 'al')`,
	} {
		if _, err := db.Exec(stmt); err != nil {
			return err
		}
	}

	show := func(label string, err error) error {
		names, cerr := columns(db)
		if cerr != nil {
			return cerr
		}
		fmt.Printf("%s\n  error:   %v\n  columns: %v\n", label, err, names)
		return nil
	}

	// 1. The schema says age is required. The table has a row and no age.
	if err := show("Schema.Create", client.Schema.Create(ctx)); err != nil {
		return err
	}

	// 2. We add age by hand, with a default, and try again.
	if _, err := db.Exec(`ALTER TABLE users ADD COLUMN age integer NOT NULL DEFAULT 0`); err != nil {
		return err
	}
	return show("Schema.Create after adding age by hand", client.Schema.Create(ctx))
}
