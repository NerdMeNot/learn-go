// Writes and deletes that are "already done", and a check that names something the model doesn't have.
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

	anne := &openfgav1.TupleKey{User: "user:anne", Relation: "viewer", Object: "document:budget"}
	write := func(label, onDuplicate string) {
		_, err := fga.Write(ctx, &openfgav1.WriteRequest{
			StoreId: store.GetId(),
			Writes:  &openfgav1.WriteRequestWrites{TupleKeys: []*openfgav1.TupleKey{anne}, OnDuplicate: onDuplicate},
		})
		fmt.Printf("%-28s err=%v\n", label, err)
	}
	write("write:", "")
	write("write again:", "")
	write(`write again, "ignore":`, "ignore")

	check := func(label, user, relation, object string) {
		res, err := fga.Check(ctx, &openfgav1.CheckRequest{
			StoreId:  store.GetId(),
			TupleKey: &openfgav1.CheckRequestTupleKey{User: user, Relation: relation, Object: object},
		})
		fmt.Printf("%-28s allowed=%v err=%v\n", label, res.GetAllowed(), err)
	}
	check("anne, viewer, budget:", "user:anne", "viewer", "document:budget")
	check("anne, viewer, budgt (typo):", "user:anne", "viewer", "document:budgt")
	check("anne, viewr (typo), budget:", "user:anne", "viewr", "document:budget")
	check("anne, viewer, docment:budget:", "user:anne", "viewer", "docment:budget")
}
