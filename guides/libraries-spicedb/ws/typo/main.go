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

func user(id string) *v1.SubjectReference {
	return &v1.SubjectReference{Object: &v1.ObjectReference{ObjectType: "user", ObjectId: id}}
}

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

	// We meant to give zoe the plan. The "o" and the "e" got swapped.
	written, err := client.WriteRelationships(ctx, &v1.WriteRelationshipsRequest{
		Updates: []*v1.RelationshipUpdate{{
			Operation: v1.RelationshipUpdate_OPERATION_TOUCH,
			Relationship: &v1.Relationship{
				Resource: &v1.ObjectReference{ObjectType: "document", ObjectId: "plan"},
				Relation: "viewer",
				Subject:  user("zeo"),
			},
		}},
	})
	fmt.Println("grant the plan to user:zeo, error =", err)
	if err != nil {
		log.Fatal(err)
	}

	check := func(label, objectType, permission string, subject *v1.SubjectReference) {
		resp, err := client.CheckPermission(ctx, &v1.CheckPermissionRequest{
			Consistency: &v1.Consistency{
				Requirement: &v1.Consistency_AtLeastAsFresh{AtLeastAsFresh: written.WrittenAt},
			},
			Resource:   &v1.ObjectReference{ObjectType: objectType, ObjectId: "plan"},
			Permission: permission,
			Subject:    subject,
		})
		if err != nil {
			fmt.Printf("%-26s error: %v\n", label, err)
			return
		}
		fmt.Printf("%-26s %v\n", label, resp.Permissionship)
	}
	check("zoe, who we meant:", "document", "view", user("zoe"))
	check("zeo, who got it:", "document", "view", user("zeo"))
	check("permission \"veiw\":", "document", "veiw", user("zoe"))
	check("type \"documents\":", "documents", "view", user("zoe"))
}
