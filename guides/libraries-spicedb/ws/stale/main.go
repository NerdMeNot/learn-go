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

const schema = `
definition user {}

definition document {
	relation viewer: user
	permission view = viewer
}`

func main() {
	ctx := context.Background()
	client, err := authzed.NewClient("localhost:50051",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpcutil.WithInsecureBearerToken("dev-only-key"))
	if err != nil {
		log.Fatal(err)
	}
	if _, err := client.WriteSchema(ctx, &v1.WriteSchemaRequest{Schema: schema}); err != nil {
		log.Fatal(err)
	}

	// Grant access, then ask straight away, with no consistency set at all.
	const rounds = 200
	misses := 0
	for i := range rounds {
		user := &v1.SubjectReference{Object: &v1.ObjectReference{
			ObjectType: "user", ObjectId: fmt.Sprintf("u%d", i),
		}}
		doc := &v1.ObjectReference{ObjectType: "document", ObjectId: "plan"}

		_, err := client.WriteRelationships(ctx, &v1.WriteRelationshipsRequest{
			Updates: []*v1.RelationshipUpdate{{
				Operation: v1.RelationshipUpdate_OPERATION_TOUCH,
				Relationship: &v1.Relationship{
					Resource: doc,
					Relation: "viewer",
					Subject:  user,
				},
			}},
		})
		if err != nil {
			log.Fatal(err)
		}
		resp, err := client.CheckPermission(ctx, &v1.CheckPermissionRequest{
			Resource:   doc,
			Permission: "view",
			Subject:    user,
		})
		if err != nil {
			log.Fatal(err)
		}
		if resp.Permissionship != v1.CheckPermissionResponse_PERMISSIONSHIP_HAS_PERMISSION {
			misses++
		}
	}
	fmt.Printf("%d grants, each checked straight away: %d came back denied\n", rounds, misses)
}
