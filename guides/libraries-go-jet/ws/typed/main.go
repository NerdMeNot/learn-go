package main

import (
	"fmt"

	. "example.com/library/gen/table"
	. "github.com/go-jet/jet/v2/sqlite"
)

func main() {
	// A string column compared with a number.
	stmt := SELECT(Book.Title).FROM(Book).WHERE(Book.Title.EQ(Int(200)))
	fmt.Println(stmt.Sql())

	// A column that isn't there.
	fmt.Println(Book.Titel)
}
