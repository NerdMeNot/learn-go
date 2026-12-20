package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	_ "modernc.org/sqlite"

	"example.com/app/ent"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	ctx := context.Background()
	log.SetFlags(0)

	db, err := sql.Open("sqlite", "file:nplus1?mode=memory&cache=shared&_pragma=foreign_keys(1)")
	if err != nil {
		return err
	}
	client := ent.NewClient(ent.Driver(entsql.OpenDB(dialect.SQLite, db)))
	defer client.Close()
	if err := client.Schema.Create(ctx); err != nil {
		return err
	}

	for i, name := range []string{"Alice", "Bob", "Carol"} {
		u, err := client.User.Create().SetName(name).SetEmail(name + "@example.com").SetAge(30 + i).Save(ctx)
		if err != nil {
			return err
		}
		if _, err := client.Post.Create().SetTitle("Hello from " + name).SetAuthor(u).Save(ctx); err != nil {
			return err
		}
	}

	// Debug() returns a client that prints every statement it runs.
	debug := client.Debug()

	fmt.Println("-- walk each user's posts")
	users, err := debug.User.Query().All(ctx)
	if err != nil {
		return err
	}
	for _, u := range users {
		posts, err := u.QueryPosts().All(ctx)
		if err != nil {
			return err
		}
		fmt.Println(u.Name, "wrote", len(posts))
	}

	fmt.Println("-- ask for the posts up front")
	users, err = debug.User.Query().WithPosts().All(ctx)
	if err != nil {
		return err
	}
	for _, u := range users {
		fmt.Println(u.Name, "wrote", len(u.Edges.Posts))
	}
	return nil
}
