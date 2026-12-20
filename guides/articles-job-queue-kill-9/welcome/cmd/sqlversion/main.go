// Command sqlversion prints the version of the SQLite compiled into this
// program by modernc.org/sqlite (not the sqlite3 shell's).
package main

import (
	"fmt"
	"log"

	"example.com/welcome/queue"
)

func main() {
	db, err := queue.Open(":memory:")
	if err != nil {
		log.Fatal(err)
	}
	var v string
	if err := db.QueryRow(`SELECT sqlite_version()`).Scan(&v); err != nil {
		log.Fatal(err)
	}
	fmt.Println("SQLite", v)
}
