package main

import (
	"database/sql"
	"fmt"
	"log"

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

	var long []model.Book
	err = SELECT(Book.AllColumns).FROM(Book).WHERE(Book.Pages.GT(Int(300))).Query(db, &long)
	if err != nil {
		log.Fatal(err)
	}
	for _, b := range long {
		fmt.Println(b.Title)
	}
}
