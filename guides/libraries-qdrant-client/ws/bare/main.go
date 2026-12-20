package main

import (
	"context"
	"fmt"
	"log"

	"github.com/qdrant/go-client/qdrant"
)

func main() {
	ctx := context.Background()
	client, err := qdrant.NewClient(&qdrant.Config{})
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	err = client.CreateCollection(ctx, &qdrant.CreateCollection{
		CollectionName: "notes",
		VectorsConfig:  qdrant.NewVectorsConfig(&qdrant.VectorParams{Size: 4, Distance: qdrant.Distance_Cosine}),
	})
	if err != nil {
		log.Fatal(err)
	}

	var points []*qdrant.PointStruct
	for i := uint64(1); i <= 25; i++ {
		points = append(points, &qdrant.PointStruct{
			Id:      qdrant.NewIDNum(i),
			Vectors: qdrant.NewVectors(float32(i), 3, 4, 1),
			Payload: qdrant.NewValueMap(map[string]any{"title": fmt.Sprintf("Note %d", i)}),
		})
	}
	if _, err := client.Upsert(ctx, &qdrant.UpsertPoints{CollectionName: "notes", Points: points}); err != nil {
		log.Fatal(err)
	}

	// The README's own first search: a collection name and a query, nothing else.
	hits, err := client.Query(ctx, &qdrant.QueryPoints{
		CollectionName: "notes",
		Query:          qdrant.NewQuery(1, 1, 1, 1),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("25 points stored, hits returned:", len(hits))
	fmt.Printf("best hit: id %d, score %.3f, title %q\n", hits[0].Id.GetNum(), hits[0].Score, hits[0].Payload["title"].GetStringValue())

	// The same search, asking for what you want.
	hits, err = client.Query(ctx, &qdrant.QueryPoints{
		CollectionName: "notes",
		Query:          qdrant.NewQuery(1, 1, 1, 1),
		Limit:          qdrant.PtrOf(uint64(25)),
		WithPayload:    qdrant.NewWithPayload(true),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("with Limit 25 and WithPayload, hits returned:", len(hits))
	fmt.Printf("best hit: id %d, score %.3f, title %q\n", hits[0].Id.GetNum(), hits[0].Score, hits[0].Payload["title"].GetStringValue())
}
