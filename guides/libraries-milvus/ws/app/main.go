package main

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"example.com/milvus/fake"
	"github.com/milvus-io/milvus/client/v3/entity"
	"github.com/milvus-io/milvus/client/v3/index"
	"github.com/milvus-io/milvus/client/v3/milvusclient"
)

func main() {
	// The stand-in server (see the fake folder). With a real Milvus you'd
	// pass its address instead, "localhost:19530" by default.
	srv, addr, stop := fake.Start()
	defer stop()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cli, err := milvusclient.New(ctx, &milvusclient.ClientConfig{Address: addr})
	if err != nil {
		log.Fatal(err)
	}
	defer cli.Close(ctx)

	// A collection is a table. This one has an id Milvus makes up, a title
	// and a vector of three numbers.
	schema := entity.NewSchema().
		WithField(entity.NewField().WithName("id").WithDataType(entity.FieldTypeInt64).WithIsPrimaryKey(true).WithIsAutoID(true)).
		WithField(entity.NewField().WithName("title").WithDataType(entity.FieldTypeVarChar).WithMaxLength(200)).
		WithField(entity.NewField().WithName("vector").WithDataType(entity.FieldTypeFloatVector).WithDim(3))
	err = cli.CreateCollection(ctx, milvusclient.NewCreateCollectionOption("articles", schema).
		WithIndexOptions(milvusclient.NewCreateIndexOption("articles", "vector", index.NewAutoIndex(entity.COSINE))))
	if err != nil {
		log.Fatal(err)
	}

	// Pretend embeddings: the three numbers mean (pets, cooking, computers).
	titles := []string{
		"Teaching a puppy to sit",
		"Why cats knock things off tables",
		"Feeding a sourdough starter",
		"A weeknight pasta",
		"Debugging a memory leak",
	}
	vectors := [][]float32{
		{0.9, 0.1, 0.0},
		{0.95, 0.0, 0.1},
		{0.0, 0.95, 0.1},
		{0.1, 0.9, 0.0},
		{0.0, 0.05, 0.95},
	}
	inserted, err := cli.Insert(ctx, milvusclient.NewColumnBasedInsertOption("articles").
		WithVarcharColumn("title", titles).
		WithFloatVectorColumn("vector", 3, vectors))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("inserted", inserted.InsertCount, "rows")

	// "My dog won't stop barking", as three made-up numbers.
	query := entity.FloatVector{0.85, 0.1, 0.1}
	results, err := cli.Search(ctx, milvusclient.NewSearchOption("articles", 3, []entity.Vector{query}).
		WithOutputFields("title"))
	if err != nil {
		log.Fatal(err)
	}
	for _, rs := range results {
		if rs.Err != nil {
			log.Fatal(rs.Err)
		}
		for i := 0; i < rs.ResultCount; i++ {
			title, _ := rs.GetColumn("title").GetAsString(i)
			id, _ := rs.IDs.GetAsInt64(i)
			fmt.Printf("%.3f  id %d  %s\n", rs.Scores[i], id, title)
		}
	}

	fmt.Println()
	fmt.Println("calls the client made:", strings.Join(srv.Calls("ClientHeartbeat"), ", "))
}
