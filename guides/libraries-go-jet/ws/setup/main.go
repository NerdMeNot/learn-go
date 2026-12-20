// Command setup makes library.db: two tables and a few rows. Jet's generator reads this file.
package main

import (
	"database/sql"
	"log"

	_ "github.com/mattn/go-sqlite3"
)

const schema = `
CREATE TABLE author (
	id   INTEGER PRIMARY KEY NOT NULL,
	name TEXT NOT NULL,
	born INTEGER
);
CREATE TABLE book (
	id        INTEGER PRIMARY KEY NOT NULL,
	author_id INTEGER NOT NULL REFERENCES author (id),
	title     TEXT NOT NULL,
	pages     INTEGER NOT NULL
);
INSERT INTO author (id, name, born) VALUES
	(1, 'Ursula K. Le Guin', 1929),
	(2, 'Terry Pratchett', 1948),
	(3, 'Anonymous', NULL);
INSERT INTO book (author_id, title, pages) VALUES
	(1, 'A Wizard of Earthsea', 183),
	(1, 'The Dispossessed', 387),
	(2, 'Mort', 316);
`

func main() {
	log.SetFlags(0)
	db, err := sql.Open("sqlite3", "library.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(schema); err != nil {
		log.Fatal(err)
	}
}
