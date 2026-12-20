// Command notes keeps notes in a SQLite database.
//
//	notes add <title> [body]   add a note
//	notes done <id>            mark a note done
//	notes list                 list every note
//	notes open                 list the notes not done yet
package main

import (
	"context"
	"database/sql"
	"flag"
	"fmt"
	"os"
	"strconv"

	"github.com/pressly/goose/v3"
	_ "modernc.org/sqlite" // registers the "sqlite" driver; pure Go, no cgo

	"example.com/notes/db/migrations"
	"example.com/notes/internal/store"
)

func main() {
	dbPath := flag.String("db", "app.db", "the SQLite database file")
	flag.Parse()
	if err := run(context.Background(), *dbPath, flag.Args()); err != nil {
		fmt.Fprintln(os.Stderr, "notes:", err)
		os.Exit(1)
	}
}

// open opens the database and applies any migration it has not had yet.
func open(ctx context.Context, path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	if err := migrate(ctx, db); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

// migrate applies the embedded migrations with goose's Provider API.
func migrate(ctx context.Context, db *sql.DB) error {
	p, err := goose.NewProvider(goose.DialectSQLite3, db, migrations.FS)
	if err != nil {
		return err
	}
	_, err = p.Up(ctx)
	return err
}

func run(ctx context.Context, path string, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: notes add|done|list|open")
	}
	db, err := open(ctx, path)
	if err != nil {
		return err
	}
	defer db.Close()
	q := store.New(db)

	switch args[0] {
	case "add":
		if len(args) < 2 {
			return fmt.Errorf("usage: notes add <title> [body]")
		}
		p := store.CreateNoteParams{Title: args[1]}
		if len(args) > 2 {
			p.Body = args[2]
		}
		n, err := q.CreateNote(ctx, p)
		if err != nil {
			return err
		}
		fmt.Printf("added #%d %q\n", n.ID, n.Title)
	case "done":
		if len(args) < 2 {
			return fmt.Errorf("usage: notes done <id>")
		}
		id, err := strconv.ParseInt(args[1], 10, 64)
		if err != nil {
			return fmt.Errorf("bad id %q", args[1])
		}
		n, err := q.MarkDone(ctx, id)
		if err != nil {
			return err
		}
		if n == 0 {
			return fmt.Errorf("no open note #%d", id)
		}
		fmt.Printf("done #%d\n", id)
	case "list":
		notes, err := q.ListNotes(ctx)
		if err != nil {
			return err
		}
		for _, n := range notes {
			mark := " "
			if n.DoneAt.Valid {
				mark = "x"
			}
			fmt.Printf("[%s] #%d %s\n", mark, n.ID, n.Title)
		}
	case "open":
		notes, err := q.ListOpen(ctx)
		if err != nil {
			return err
		}
		for _, n := range notes {
			fmt.Printf("#%d %s\n", n.ID, n.Title)
		}
	default:
		return fmt.Errorf("unknown command %q", args[0])
	}
	return nil
}
