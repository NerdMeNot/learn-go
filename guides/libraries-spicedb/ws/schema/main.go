package main

import (
	"context"
	"fmt"
	"log"

	v1 "github.com/authzed/authzed-go/proto/authzed/api/v1"
	authzed "github.com/authzed/authzed-go/v1"
	"github.com/authzed/grpcutil"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

const v1Schema = `
definition user {}

definition document {
	relation viewer: user
	permission view = viewer
}`

// Version 2 adds folders. It leaves out document.
const v2Schema = `
definition user {}

definition folder {
	relation viewer: user
}`

func main() {
	ctx := context.Background()
	client, err := authzed.NewClient("localhost:50051",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpcutil.WithInsecureBearerToken("dev-only-key"))
	if err != nil {
		log.Fatal(err)
	}

	write := func(label, schema string) {
		_, err := client.WriteSchema(ctx, &v1.WriteSchemaRequest{Schema: schema})
		fmt.Printf("%s: error = %v\n", label, err)
	}
	show := func() {
		resp, err := client.ReadSchema(ctx, &v1.ReadSchemaRequest{})
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("the schema now:\n%s\n", resp.SchemaText)
	}

	write("write version 1", v1Schema)
	write("write version 2", v2Schema)
	show()

	// Put document back, give it a relationship, and try version 2 again.
	write("write version 1 again", v1Schema)
	_, err = client.WriteRelationships(ctx, &v1.WriteRelationshipsRequest{
		Updates: []*v1.RelationshipUpdate{{
			Operation: v1.RelationshipUpdate_OPERATION_TOUCH,
			Relationship: &v1.Relationship{
				Resource: &v1.ObjectReference{ObjectType: "document", ObjectId: "plan"},
				Relation: "viewer",
				Subject:  &v1.SubjectReference{Object: &v1.ObjectReference{ObjectType: "user", ObjectId: "zoe"}},
			},
		}},
	})
	if err != nil {
		log.Fatal(err)
	}
	write("write version 2 with data", v2Schema)
}
