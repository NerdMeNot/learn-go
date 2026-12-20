package main

import (
	"context"
	"fmt"
	"log"

	"github.com/qdrant/go-client/qdrant"
)

// A real embedding model turns text into hundreds of numbers. These vectors
// are made by hand so the program stays short. The four numbers mean
// (pets, cooking, travel, money), and nothing here knows what a word is.
var articles = []struct {
	title, section string
	vector         []float32
}{
	{"Adopting a rescue dog", "pets", []float32{0.9, 0.1, 0.2, 0.1}},
	{"Feeding a fussy cat", "pets", []float32{0.8, 0.5, 0.0, 0.1}},
	{"Carbonara without cream", "food", []float32{0.0, 0.9, 0.2, 0.0}},
	{"Packing for a week in Lisbon", "travel", []float32{0.1, 0.2, 0.9, 0.2}},
	{"A budget for a long weekend away", "travel", []float32{0.0, 0.1, 0.6, 0.7}},
	{"Splitting a restaurant bill", "money", []float32{0.0, 0.5, 0.1, 0.7}},
}

func main() {
	ctx := context.Background()
	client, err := qdrant.NewClient(&qdrant.Config{Host: "localhost", Port: 6334})
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	err = client.CreateCollection(ctx, &qdrant.CreateCollection{
		CollectionName: "help",
		VectorsConfig: qdrant.NewVectorsConfig(&qdrant.VectorParams{
			Size:     4,
			Distance: qdrant.Distance_Cosine,
		}),
	})
	if err != nil {
		log.Fatal(err)
	}

	var points []*qdrant.PointStruct
	for i, a := range articles {
		points = append(points, &qdrant.PointStruct{
			Id:      qdrant.NewIDNum(uint64(i + 1)),
			Vectors: qdrant.NewVectors(a.vector...),
			Payload: qdrant.NewValueMap(map[string]any{"title": a.title, "section": a.section}),
		})
	}
	if _, err := client.Upsert(ctx, &qdrant.UpsertPoints{CollectionName: "help", Points: points}); err != nil {
		log.Fatal(err)
	}

	// "What should I cook for my kitten?" is mostly pets, quite a lot of cooking.
	question := qdrant.NewQuery(0.7, 0.6, 0.0, 0.0)

	fmt.Println("Everywhere:")
	search(ctx, client, &qdrant.QueryPoints{
		CollectionName: "help",
		Query:          question,
		Limit:          qdrant.PtrOf(uint64(3)),
		WithPayload:    qdrant.NewWithPayload(true),
	})

	fmt.Println("Only the food section:")
	search(ctx, client, &qdrant.QueryPoints{
		CollectionName: "help",
		Query:          question,
		Filter:         &qdrant.Filter{Must: []*qdrant.Condition{qdrant.NewMatch("section", "food")}},
		Limit:          qdrant.PtrOf(uint64(3)),
		WithPayload:    qdrant.NewWithPayload(true),
	})
}

func search(ctx context.Context, client *qdrant.Client, q *qdrant.QueryPoints) {
	hits, err := client.Query(ctx, q)
	if err != nil {
		log.Fatal(err)
	}
	for _, h := range hits {
		fmt.Printf("  %.3f  %s\n", h.Score, h.Payload["title"].GetStringValue())
	}
}
