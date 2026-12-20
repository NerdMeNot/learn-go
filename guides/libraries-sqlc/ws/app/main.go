// Three queries from query.sql, called as Go functions. Everything in package db
// was written by `sqlc generate`.
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"example.com/app/db"
)

func main() {
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close(ctx)
	q := db.New(conn)

	id, err := q.AddCustomer(ctx, db.AddCustomerParams{
		Email: "ada@example.com",
		Name:  "Ada",
		City:  pgtype.Text{String: "London", Valid: true},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("added Ada with id", id)

	// No City: the column allows NULL, so the zero value is NULL.
	id, err = q.AddCustomer(ctx, db.AddCustomerParams{Email: "grace@example.com", Name: "Grace"})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("added Grace with id", id)

	ada, err := q.CustomerByEmail(ctx, "ada@example.com")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("by email: %+v\n", ada)

	customers, err := q.ListCustomers(ctx)
	if err != nil {
		log.Fatal(err)
	}
	for _, c := range customers {
		if c.City.Valid {
			fmt.Printf("%s lives in %s\n", c.Name, c.City.String)
		} else {
			fmt.Printf("%s hasn't told us where they live\n", c.Name)
		}
	}
}
