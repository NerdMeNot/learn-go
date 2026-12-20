package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type Book struct {
	ID    bson.ObjectID `bson:"_id,omitempty"`
	Title string        `bson:"title"`
	Pages int           `bson:"pages"`
	Tags  []string      `bson:"tags"`
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client, err := mongo.Connect(options.Client().ApplyURI("mongodb://127.0.0.1:27017"))
	if err != nil {
		log.Fatal(err)
	}
	defer client.Disconnect(ctx)

	books := client.Database("shelf").Collection("books")
	if err := books.Drop(ctx); err != nil {
		log.Fatal(err)
	}

	_, err = books.InsertMany(ctx, []Book{
		{Title: "Dune", Pages: 412, Tags: []string{"scifi", "classic"}},
		{Title: "Emma", Pages: 474, Tags: []string{"classic"}},
		{Title: "Piranesi", Pages: 272, Tags: []string{"fantasy"}},
		{Title: "Cat's Cradle", Pages: 192, Tags: []string{"scifi"}},
	})
	if err != nil {
		log.Fatal(err)
	}

	// Classics over 300 pages, longest first.
	filter := bson.D{
		{Key: "tags", Value: "classic"},
		{Key: "pages", Value: bson.D{{Key: "$gt", Value: 300}}},
	}
	cur, err := books.Find(ctx, filter, options.Find().SetSort(bson.D{{Key: "pages", Value: -1}}))
	if err != nil {
		log.Fatal(err)
	}
	var found []Book
	if err := cur.All(ctx, &found); err != nil {
		log.Fatal(err)
	}
	for _, b := range found {
		fmt.Printf("%-6s %d pages, has an id: %v\n", b.Title, b.Pages, !b.ID.IsZero())
	}

	// One document that is not there.
	var b Book
	err = books.FindOne(ctx, bson.D{{Key: "title", Value: "Ulysses"}}).Decode(&b)
	fmt.Println("Ulysses:", err, errors.Is(err, mongo.ErrNoDocuments))

	// Many documents that are not there.
	cur, err = books.Find(ctx, bson.D{{Key: "title", Value: "Ulysses"}})
	var none []Book
	if err == nil {
		err = cur.All(ctx, &none)
	}
	fmt.Println("Find, no match:", len(none), "books, error:", err)
}
