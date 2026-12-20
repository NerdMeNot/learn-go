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
	"google.golang.org/protobuf/types/known/structpb"
)

const schema = `
caveat office_hours(hour int) {
	hour >= 9 && hour < 17
}

definition user {}

definition document {
	relation viewer: user with office_hours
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

	zoe := &v1.SubjectReference{Object: &v1.ObjectReference{ObjectType: "user", ObjectId: "zoe"}}
	doc := &v1.ObjectReference{ObjectType: "document", ObjectId: "plan"}

	// Zoe can see the plan, but only in office hours.
	written, err := client.WriteRelationships(ctx, &v1.WriteRelationshipsRequest{
		Updates: []*v1.RelationshipUpdate{{
			Operation: v1.RelationshipUpdate_OPERATION_TOUCH,
			Relationship: &v1.Relationship{
				Resource:       doc,
				Relation:       "viewer",
				Subject:        zoe,
				OptionalCaveat: &v1.ContextualizedCaveat{CaveatName: "office_hours"},
			},
		}},
	})
	if err != nil {
		log.Fatal(err)
	}

	check := func(label string, caveatContext *structpb.Struct) {
		resp, err := client.CheckPermission(ctx, &v1.CheckPermissionRequest{
			Consistency: &v1.Consistency{
				Requirement: &v1.Consistency_AtLeastAsFresh{AtLeastAsFresh: written.WrittenAt},
			},
			Resource:   doc,
			Permission: "view",
			Subject:    zoe,
			Context:    caveatContext,
		})
		if err != nil {
			log.Fatal(err)
		}
		denied := resp.Permissionship == v1.CheckPermissionResponse_PERMISSIONSHIP_NO_PERMISSION
		allowed := resp.Permissionship == v1.CheckPermissionResponse_PERMISSIONSHIP_HAS_PERMISSION
		fmt.Printf("%-22s %-38v denied=%-5v allowed=%v\n", label, resp.Permissionship, denied, allowed)
	}
	at := func(hour int) *structpb.Struct {
		s, err := structpb.NewStruct(map[string]any{"hour": hour})
		if err != nil {
			log.Fatal(err)
		}
		return s
	}
	check("at 10:", at(10))
	check("at 22:", at(22))
	check("no context given:", nil)
}
