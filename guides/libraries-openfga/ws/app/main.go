// A document app's permissions in OpenFGA, run in-process with the in-memory
// datastore: a model, five tuples, and the questions you'd ask at request time.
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

type group
  relations
    define member: [user]

type folder
  relations
    define viewer: [user, group#member]

type document
  relations
    define parent: [folder]
    define owner: [user]
    define editor: [user, group#member] or owner
    define viewer: [user, group#member] or editor or viewer from parent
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

	tuple := func(user, relation, object string) *openfgav1.TupleKey {
		return &openfgav1.TupleKey{User: user, Relation: relation, Object: object}
	}
	if _, err := fga.Write(ctx, &openfgav1.WriteRequest{
		StoreId: store.GetId(),
		Writes: &openfgav1.WriteRequestWrites{TupleKeys: []*openfgav1.TupleKey{
			tuple("user:anne", "member", "group:finance"),
			tuple("group:finance#member", "viewer", "folder:q4"),
			tuple("folder:q4", "parent", "document:budget"),
			tuple("user:ben", "owner", "document:memo"),
		}},
	}); err != nil {
		log.Fatal(err)
	}

	can := func(user, relation, object string) {
		res, err := fga.Check(ctx, &openfgav1.CheckRequest{
			StoreId:  store.GetId(),
			TupleKey: &openfgav1.CheckRequestTupleKey{User: user, Relation: relation, Object: object},
		})
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("%-9s %-6s %-16s %v\n", user, relation, object, res.GetAllowed())
	}
	can("user:anne", "viewer", "document:budget")
	can("user:anne", "editor", "document:budget")
	can("user:ben", "viewer", "document:memo")
	can("user:ben", "viewer", "document:budget")

	objs, err := fga.ListObjects(ctx, &openfgav1.ListObjectsRequest{
		StoreId: store.GetId(), User: "user:anne", Relation: "viewer", Type: "document",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("anne can view:", objs.GetObjects())

	users, err := fga.ListUsers(ctx, &openfgav1.ListUsersRequest{
		StoreId:     store.GetId(),
		Object:      &openfgav1.Object{Type: "document", Id: "budget"},
		Relation:    "viewer",
		UserFilters: []*openfgav1.UserTypeFilter{{Type: "user"}},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Print("who can view the budget:")
	for _, u := range users.GetUsers() {
		fmt.Print(" ", u.GetObject().GetType(), ":", u.GetObject().GetId())
	}
	fmt.Println()

	// Anne leaves finance: one tuple goes, and everything she reached through it goes too.
	if _, err := fga.Write(ctx, &openfgav1.WriteRequest{
		StoreId: store.GetId(),
		Deletes: &openfgav1.WriteRequestDeletes{TupleKeys: []*openfgav1.TupleKeyWithoutCondition{
			{User: "user:anne", Relation: "member", Object: "group:finance"},
		}},
	}); err != nil {
		log.Fatal(err)
	}
	fmt.Println("-- anne leaves the finance group --")
	can("user:anne", "viewer", "document:budget")
}
