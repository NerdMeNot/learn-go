package main

import (
	"database/sql"
	"fmt"
	"os"
	"time"

	_ "github.com/duckdb/duckdb-go/v2"
)

// go run ./lock hold   opens the file and keeps it open for a while
// go run ./lock try    opens the same file from a second process
func main() {
	db, err := sql.Open("duckdb", "/tmp/shop.db")
	if err != nil {
		fmt.Println("sql.Open failed:", err)
		return
	}
	defer db.Close()

	var n int
	if err := db.QueryRow(`SELECT 42`).Scan(&n); err != nil {
		fmt.Println("query failed:", err)
		return
	}
	if len(os.Args) > 1 && os.Args[1] == "hold" {
		fmt.Println("holding /tmp/shop.db")
		time.Sleep(20 * time.Second)
		return
	}
	fmt.Println("second process got in")
}
