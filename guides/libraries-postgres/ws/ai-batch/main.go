package main

import (
	"context"
	"fmt"
	"os"

	"github.com/jackc/pgx/v5"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Println("usage: userapp EMAIL")
		os.Exit(2)
	}
	fmt.Println("looking up", os.Args[1])

	if err := run(context.Background()); err != nil {
		fmt.Fprintln(os.Stderr, "userapp:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		return fmt.Errorf("DATABASE_URL is not set")
	}
	conn, err := pgx.Connect(ctx, url)
	if err != nil {
		return fmt.Errorf("connect to database: %w", err)
	}
	defer conn.Close(ctx)

	// Sample data. Emails are unique, so a second run fails here.
	err = CreateUsers(ctx, conn, []User{
		{Email: "alice@example.com", Name: "Alice"},
		{Email: "alan@example.com", Name: "Alan"},
	})
	if err != nil {
		return err
	}

	users, err := FindUsersByNamePrefix(ctx, conn, "Al")
	if err != nil {
		return err
	}
	for _, u := range users {
		fmt.Println(u.ID, u.Email, u.Name)
	}
	return nil
}
