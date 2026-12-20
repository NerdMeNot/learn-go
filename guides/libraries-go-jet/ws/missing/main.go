package main

import (
	"database/sql"
	"fmt"
	"log"

	"github.com/go-jet/jet/v2/qrm"
	_ "github.com/mattn/go-sqlite3"

	"example.com/library/gen/model"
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

	// We select the title and forget the pages.
	stmt := SELECT(Book.Title).FROM(Book).ORDER_BY(Book.ID.ASC())

	var books []model.Book
	if err := stmt.Query(db, &books); err != nil {
		log.Fatal(err)
	}
	for _, b := range books {
		fmt.Printf("%s: %d pages\n", b.Title, b.Pages)
	}

	// The same query with strict mapping on. It panics; we catch that only to print it.
	qrm.GlobalConfig.StrictFieldMapping = true
	func() {
		defer func() { fmt.Println("recovered:", recover()) }()
		stmt.Query(db, &books)
	}()
}
