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

	// The columns are author_id, title, pages. The values are title, author_id, pages.
	_, err = Book.INSERT(Book.AuthorID, Book.Title, Book.Pages).
		VALUES("Guards! Guards!", 2, 416).
		Exec(db)
	fmt.Println("insert error:", err)

	var books []model.Book
	err = SELECT(Book.AllColumns).FROM(Book).ORDER_BY(Book.ID.ASC()).Query(db, &books)
	fmt.Println("select error:", err)
}
