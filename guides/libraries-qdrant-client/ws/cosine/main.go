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

	for _, distance := range []qdrant.Distance{
		qdrant.Distance_Cosine, qdrant.Distance_Dot, qdrant.Distance_Euclid,
	} {
		name := distance.String()
		err := client.CreateCollection(ctx, &qdrant.CreateCollection{
			CollectionName: name,
			VectorsConfig:  qdrant.NewVectorsConfig(&qdrant.VectorParams{Size: 2, Distance: distance}),
		})
		if err != nil {
			log.Fatal(err)
		}
		_, err = client.Upsert(ctx, &qdrant.UpsertPoints{CollectionName: name, Points: []*qdrant.PointStruct{
			{Id: qdrant.NewIDNum(1), Vectors: qdrant.NewVectors(3, 4)},
			{Id: qdrant.NewIDNum(2), Vectors: qdrant.NewVectors(0, 1)},
		}})
		if err != nil {
			log.Fatal(err)
		}

		// Ask for exactly the first vector we stored.
		hits, err := client.Query(ctx, &qdrant.QueryPoints{
			CollectionName: name,
			Query:          qdrant.NewQuery(3, 4),
			WithVectors:    qdrant.NewWithVectors(true),
		})
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(name)
		for _, h := range hits {
			stored := h.Vectors.GetVector().GetDense().GetData()
			fmt.Printf("  point %d: score %v, stored as %v\n", h.Id.GetNum(), h.Score, stored)
		}
	}
}
