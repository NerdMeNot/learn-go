package main

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/mattn/go-sqlite3"

	. "example.com/library/gen/table"
	. "github.com/go-jet/jet/v2/sqlite"
)

func main() {
	log.SetFlags(0)
	db, err := sql.Open("sqlite3", "library.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// Forgot the WHERE. The panic is caught here only so we can print it.
	func() {
		defer func() { fmt.Println("recovered:", recover()) }()
		Book.DELETE().Exec(db)
	}()

	// Really meaning every row takes a condition that is always true.
	res, err := Book.DELETE().WHERE(Bool(true)).Exec(db)
	if err != nil {
		log.Fatal(err)
	}
	n, _ := res.RowsAffected()
	fmt.Println("rows deleted:", n)
}
