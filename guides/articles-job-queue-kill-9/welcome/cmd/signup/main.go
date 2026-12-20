// Command signup signs users up the way the web app does, from the command
// line: signup ada@example.com grace@example.com, or signup -n 1000.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"

	"example.com/welcome/queue"
)

func main() {
	dbPath := flag.String("db", "jobs.db", "the SQLite database")
	n := flag.Int("n", 0, "sign up user1@example.com to userN@example.com")
	flag.Parse()
	log.SetFlags(0)
	ctx := context.Background()

	db, err := queue.Open(*dbPath)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	if err := queue.Create(ctx, db); err != nil {
		log.Fatal(err)
	}
	emails := flag.Args()
	for i := 1; i <= *n; i++ {
		emails = append(emails, fmt.Sprintf("user%d@example.com", i))
	}
	for _, email := range emails {
		if err := queue.Signup(ctx, db, email); err != nil {
			log.Fatalf("%s: %v", email, err)
		}
	}
	fmt.Printf("signed up %d user(s), %d welcome email(s) queued\n", len(emails), len(emails))
}
