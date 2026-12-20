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
		CollectionName: "shop",
		VectorsConfig:  qdrant.NewVectorsConfig(&qdrant.VectorParams{Size: 2, Distance: qdrant.Distance_Cosine}),
	})
	if err != nil {
		log.Fatal(err)
	}
	_, err = client.Upsert(ctx, &qdrant.UpsertPoints{CollectionName: "shop", Points: []*qdrant.PointStruct{{
		Id:      qdrant.NewIDNum(1),
		Vectors: qdrant.NewVectors(1, 0),
		Payload: qdrant.NewValueMap(map[string]any{"name": "mug", "price": 10}),
	}}})
	if err != nil {
		log.Fatal(err)
	}

	hits, err := client.Query(ctx, &qdrant.QueryPoints{
		CollectionName: "shop",
		Query:          qdrant.NewQuery(1, 0),
		WithPayload:    qdrant.NewWithPayload(true),
	})
	if err != nil || len(hits) != 1 {
		log.Fatal(err)
	}
	price := hits[0].Payload["price"]
	fmt.Println("price as a double: ", price.GetDoubleValue())
	fmt.Println("price as an integer:", price.GetIntegerValue())

	for _, cond := range []*qdrant.Condition{
		qdrant.NewMatch("price", "10"),
		qdrant.NewMatchInt("price", 10),
	} {
		hits, err := client.Query(ctx, &qdrant.QueryPoints{
			CollectionName: "shop",
			Query:          qdrant.NewQuery(1, 0),
			Filter:         &qdrant.Filter{Must: []*qdrant.Condition{cond}},
		})
		fmt.Printf("%T on price: %d hits, err = %v\n", cond.GetField().GetMatch().GetMatchValue(), len(hits), err)
	}
}
