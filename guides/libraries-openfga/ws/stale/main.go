// Check results are cached when you turn the cache on. Revoke access, ask again,
// then ask again with HIGHER_CONSISTENCY.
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
	fga, err := server.NewServerWithOpts(
		server.WithDatastore(ds),
		server.WithCheckQueryCacheEnabled(true), // the same option the library's own example turns on
	)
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

	anne := &openfgav1.TupleKey{User: "user:anne", Relation: "viewer", Object: "document:budget"}
	if _, err := fga.Write(ctx, &openfgav1.WriteRequest{
		StoreId: store.GetId(),
		Writes:  &openfgav1.WriteRequestWrites{TupleKeys: []*openfgav1.TupleKey{anne}},
	}); err != nil {
		log.Fatal(err)
	}

	can := func(label string, pref openfgav1.ConsistencyPreference) {
		res, err := fga.Check(ctx, &openfgav1.CheckRequest{
			StoreId:     store.GetId(),
			TupleKey:    &openfgav1.CheckRequestTupleKey{User: "user:anne", Relation: "viewer", Object: "document:budget"},
			Consistency: pref,
		})
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("%-34s allowed=%v\n", label, res.GetAllowed())
	}
	can("before revoking:", openfgav1.ConsistencyPreference_UNSPECIFIED)

	if _, err := fga.Write(ctx, &openfgav1.WriteRequest{
		StoreId: store.GetId(),
		Deletes: &openfgav1.WriteRequestDeletes{TupleKeys: []*openfgav1.TupleKeyWithoutCondition{
			{User: anne.GetUser(), Relation: anne.GetRelation(), Object: anne.GetObject()},
		}},
	}); err != nil {
		log.Fatal(err)
	}
	fmt.Println("-- tuple deleted --")
	can("asked again:", openfgav1.ConsistencyPreference_UNSPECIFIED)
	can("asked with HIGHER_CONSISTENCY:", openfgav1.ConsistencyPreference_HIGHER_CONSISTENCY)
}
