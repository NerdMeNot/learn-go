// Command rename changes the database behind Jet's back: book.pages becomes book.page_count.
package main

import (
	"database/sql"
	"log"

	_ "github.com/mattn/go-sqlite3"
)

func main() {
	log.SetFlags(0)
	db, err := sql.Open("sqlite3", "library.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec("ALTER TABLE book RENAME COLUMN pages TO page_count"); err != nil {
		log.Fatal(err)
	}
}
