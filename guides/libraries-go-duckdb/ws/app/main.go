package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"

	_ "github.com/duckdb/duckdb-go/v2"
)

const orders = `region,item,cents
north,kettle,2500
north,teapot,1800
south,kettle,2500
south,toaster,4000
south,teapot,1800
west,toaster,4000
west,toaster,4000
west,kettle,2500
`

func main() {
	dir, err := os.MkdirTemp("", "shop")
	if err != nil {
		log.Fatal(err)
	}
	defer os.RemoveAll(dir)

	csvPath := filepath.Join(dir, "orders.csv")
	if err := os.WriteFile(csvPath, []byte(orders), 0o644); err != nil {
		log.Fatal(err)
	}

	// One file on disk holds the whole database.
	dbPath := filepath.Join(dir, "shop.db")
	db, err := sql.Open("duckdb", dbPath)
	if err != nil {
		log.Fatal(err)
	}

	// DuckDB reads the CSV itself and works out the column types.
	_, err = db.Exec(fmt.Sprintf(`CREATE TABLE orders AS SELECT * FROM read_csv('%s')`, csvPath))
	if err != nil {
		log.Fatal(err)
	}

	rows, err := db.Query(`
		SELECT region, count(*), sum(cents)
		FROM orders
		GROUP BY region
		ORDER BY sum(cents) DESC`)
	if err != nil {
		log.Fatal(err)
	}
	for rows.Next() {
		var region string
		var n, cents int64
		if err := rows.Scan(&region, &n, &cents); err != nil {
			log.Fatal(err)
		}
		fmt.Printf("%-6s %d orders  $%d.%02d\n", region, n, cents/100, cents%100)
	}
	if err := rows.Err(); err != nil {
		log.Fatal(err)
	}
	rows.Close()
	db.Close()

	// Close it, open the same file again, and the data is still there.
	db, err = sql.Open("duckdb", dbPath)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	var total int
	if err := db.QueryRow(`SELECT count(*) FROM orders`).Scan(&total); err != nil {
		log.Fatal(err)
	}
	fmt.Println("after reopening:", total, "orders")
}
