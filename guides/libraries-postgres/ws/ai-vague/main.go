// Our harness, not the assistant's: it opens a connection with pgx's database/sql driver
// and calls the function the assistant wrote (users/users.go, unchanged).
package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"os"

	_ "github.com/jackc/pgx/v5/stdlib"

	"app/users"
)

func main() {
	log.SetFlags(0)
	db, err := sql.Open("pgx", os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	u, err := users.GetUserByEmail(context.Background(), db, "ada@example.com")
	fmt.Printf("ada: %+v, %v\n", u, err)

	u, err = users.GetUserByEmail(context.Background(), db, "nobody@example.com")
	fmt.Printf("nobody: %v, %v, not found: %t\n", u, err, errors.Is(err, users.ErrUserNotFound))
}
