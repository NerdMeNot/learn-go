// ListCustomers again, with the query written into the Go by hand.
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/jackc/pgx/v5"
)

type Customer struct {
	Name string
	City *string
}

func main() {
	log.SetFlags(0)
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close(ctx)

	rows, _ := conn.Query(ctx, `SELECT name, city FROM customers ORDER BY name`)
	customers, err := pgx.CollectRows(rows, pgx.RowToStructByName[Customer])
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(len(customers), "customers")
}
