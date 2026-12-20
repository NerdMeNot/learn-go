// What building SQL with Sprintf lets a caller do, and what $1 does with the same input.
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	log.SetFlags(0)
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	// Nobody has this address. It is what a caller of your API could send.
	input := "nobody@example.com' OR 'a' = 'a"

	query := fmt.Sprintf(`SELECT name FROM users WHERE email = '%s'`, input)
	fmt.Println("Sprintf:", query)
	var name string
	err = pool.QueryRow(ctx, query).Scan(&name)
	fmt.Printf("  name=%q err=%v\n", name, err)

	fmt.Printf("$1: SELECT name FROM users WHERE email = $1  with $1 = %q\n", input)
	var safe string
	err = pool.QueryRow(ctx, `SELECT name FROM users WHERE email = $1`, input).Scan(&safe)
	fmt.Printf("  name=%q err=%v\n", safe, err)
}
