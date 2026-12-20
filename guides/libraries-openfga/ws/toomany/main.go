// ListObjects with 1,100 documents Anne can view, on a server with default settings.
package main

import (
	"context"
	"fmt"
	"log"

	openfgav1 "github.com/openfga/api/proto/openfga/v1"
	parser "github.com/openfga/language/pkg/go/transformer"
	"github.com/openfga/openfga/pkg/server"
	"github.com/openfga/openfga/pkg/storage/memory"
)

const dsl = `
model
  schema 1.1

type user

type document
  relations
    define viewer: [user]
`

func main() {
	ctx := context.Background()

	ds := memory.New()
	defer ds.Close()
	fga, err := server.NewServerWithOpts(server.WithDatastore(ds))
	if err != nil {
		log.Fatal(err)
	}
	defer fga.Close()

	store, err := fga.CreateStore(ctx, &openfgav1.CreateStoreRequest{Name: "docs"})
	if err != nil {
		log.Fatal(err)
	}
	model := parser.MustTransformDSLToProto(dsl)
	if _, err := fga.WriteAuthorizationModel(ctx, &openfgav1.WriteAuthorizationModelRequest{
		StoreId:         store.GetId(),
		TypeDefinitions: model.GetTypeDefinitions(),
		SchemaVersion:   model.GetSchemaVersion(),
	}); err != nil {
		log.Fatal(err)
	}

	// A Write takes at most 100 tuples by default, so 11 writes of 100.
	const total = 1100
	for start := 0; start < total; start += 100 {
		var tuples []*openfgav1.TupleKey
		for i := start; i < start+100; i++ {
			tuples = append(tuples, &openfgav1.TupleKey{
				User: "user:anne", Relation: "viewer", Object: fmt.Sprintf("document:d%04d", i),
			})
		}
		if _, err := fga.Write(ctx, &openfgav1.WriteRequest{
			StoreId: store.GetId(),
			Writes:  &openfgav1.WriteRequestWrites{TupleKeys: tuples},
		}); err != nil {
			log.Fatal(err)
		}
	}

	res, err := fga.ListObjects(ctx, &openfgav1.ListObjectsRequest{
		StoreId: store.GetId(), User: "user:anne", Relation: "viewer", Type: "document",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("documents Anne can view:", total)
	fmt.Println("documents ListObjects returned:", len(res.GetObjects()))
	fmt.Println("error:", err)
}
