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
	"example.com/app/ent/post"
	"example.com/app/ent/user"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	ctx := context.Background()

	db, err := sql.Open("sqlite", "file:app?mode=memory&cache=shared&_pragma=foreign_keys(1)")
	if err != nil {
		return err
	}
	client := ent.NewClient(ent.Driver(entsql.OpenDB(dialect.SQLite, db)))
	defer client.Close()

	if err := client.Schema.Create(ctx); err != nil {
		return err
	}

	alice, err := client.User.Create().SetName("Alice").SetEmail("alice@example.com").SetAge(34).Save(ctx)
	if err != nil {
		return err
	}
	bob, err := client.User.Create().SetName("Bob").SetEmail("bob@example.com").SetAge(27).Save(ctx)
	if err != nil {
		return err
	}
	for _, title := range []string{"Hello, Go", "Generics, finally"} {
		if _, err := client.Post.Create().SetTitle(title).SetAuthor(alice).Save(ctx); err != nil {
			return err
		}
	}
	if _, err := client.Post.Create().SetTitle("Why I like SQL").SetAuthor(bob).Save(ctx); err != nil {
		return err
	}

	// A query is built from generated, typed pieces.
	over30, err := client.User.Query().Where(user.AgeGT(30)).All(ctx)
	if err != nil {
		return err
	}
	for _, u := range over30 {
		fmt.Printf("over 30: %s (%d)\n", u.Name, u.Age)
	}

	// An edge becomes a predicate: users who wrote a post with "Go" in the title.
	writers, err := client.User.Query().
		Where(user.HasPostsWith(post.TitleContains("Go"))).
		Order(ent.Asc(user.FieldName)).
		All(ctx)
	if err != nil {
		return err
	}
	for _, u := range writers {
		n, err := u.QueryPosts().Count(ctx)
		if err != nil {
			return err
		}
		fmt.Printf("%s has %d posts\n", u.Name, n)
	}

	// The checks in the schema run in Go, in Save.
	_, err = client.User.Create().SetName("Carol").SetEmail("carol@example.com").SetAge(-3).Save(ctx)
	fmt.Println("age -3:", err)
	_, err = client.User.Create().SetName("Alice II").SetEmail("alice@example.com").SetAge(40).Save(ctx)
	fmt.Println("same email:", err, "| constraint error:", ent.IsConstraintError(err))
	return nil
}
