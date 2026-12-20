// A library with two tables, queried through Jet's generated code.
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

	// Every author with the books of more than 150 pages they wrote.
	stmt := SELECT(
		Author.AllColumns,
		Book.AllColumns,
	).FROM(
		Author.INNER_JOIN(Book, Book.AuthorID.EQ(Author.ID)),
	).WHERE(
		Book.Pages.GT(Int(150)),
	).ORDER_BY(
		Author.Name.ASC(),
		Book.Title.ASC(),
	)

	query, args := stmt.Sql()
	fmt.Println(query)
	fmt.Println(args)

	var authors []struct {
		model.Author
		Books []model.Book
	}
	if err := stmt.Query(db, &authors); err != nil {
		log.Fatal(err)
	}
	for _, a := range authors {
		fmt.Println(a.Name)
		for _, b := range a.Books {
			fmt.Printf("  %s (%d pages)\n", b.Title, b.Pages)
		}
	}

	// Insert a row from a struct and get its new ID back.
	var added model.Book
	err = Book.INSERT(Book.MutableColumns).
		MODEL(model.Book{AuthorID: 2, Title: "Guards! Guards!", Pages: 416}).
		RETURNING(Book.ID).
		Query(db, &added)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("new book has ID", added.ID)

	// Change one column of that row.
	res, err := Book.UPDATE(Book.Pages).
		SET(Int(400)).
		WHERE(Book.ID.EQ(Int(added.ID))).
		Exec(db)
	if err != nil {
		log.Fatal(err)
	}
	n, _ := res.RowsAffected()
	fmt.Println("rows changed:", n)
}
