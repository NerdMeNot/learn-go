package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"sort"
	"strings"

	v1 "github.com/authzed/authzed-go/proto/authzed/api/v1"
	authzed "github.com/authzed/authzed-go/v1"
	"github.com/authzed/grpcutil"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

const schema = `
definition user {}

definition folder {
	relation viewer: user
	permission view = viewer
}

definition document {
	relation folder: folder
	relation owner: user
	relation viewer: user
	permission view = viewer + owner + folder->view
	permission edit = owner
}`

// obj turns "document:q3" into an object reference.
func obj(s string) *v1.ObjectReference {
	typ, id, _ := strings.Cut(s, ":")
	return &v1.ObjectReference{ObjectType: typ, ObjectId: id}
}

// rel turns "folder:budget#viewer@user:anne" into a relationship.
func rel(s string) *v1.Relationship {
	left, subject, _ := strings.Cut(s, "@")
	resource, relation, _ := strings.Cut(left, "#")
	return &v1.Relationship{
		Resource: obj(resource),
		Relation: relation,
		Subject:  &v1.SubjectReference{Object: obj(subject)},
	}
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

	var updates []*v1.RelationshipUpdate
	for _, r := range []string{
		"folder:budget#viewer@user:anne",
		"document:q3#folder@folder:budget",
		"document:q3#owner@user:carol",
		"document:memo#owner@user:ben",
	} {
		updates = append(updates, &v1.RelationshipUpdate{
			Operation:    v1.RelationshipUpdate_OPERATION_TOUCH,
			Relationship: rel(r),
		})
	}
	written, err := client.WriteRelationships(ctx, &v1.WriteRelationshipsRequest{Updates: updates})
	if err != nil {
		log.Fatal(err)
	}
	after := &v1.Consistency{Requirement: &v1.Consistency_AtLeastAsFresh{AtLeastAsFresh: written.WrittenAt}}

	can := func(c *v1.Consistency, user, permission, doc string) {
		resp, err := client.CheckPermission(ctx, &v1.CheckPermissionRequest{
			Consistency: c,
			Resource:    obj(doc),
			Permission:  permission,
			Subject:     &v1.SubjectReference{Object: obj(user)},
		})
		if err != nil {
			log.Fatal(err)
		}
		ok := resp.Permissionship == v1.CheckPermissionResponse_PERMISSIONSHIP_HAS_PERMISSION
		fmt.Printf("%-10s %-5s %-12s -> %v\n", user, permission, doc, ok)
	}
	can(after, "user:anne", "view", "document:q3")
	can(after, "user:anne", "edit", "document:q3")
	can(after, "user:carol", "edit", "document:q3")
	can(after, "user:ben", "view", "document:q3")

	docs, err := client.LookupResources(ctx, &v1.LookupResourcesRequest{
		Consistency:        after,
		ResourceObjectType: "document",
		Permission:         "view",
		Subject:            &v1.SubjectReference{Object: obj("user:anne")},
	})
	if err != nil {
		log.Fatal(err)
	}
	var viewable []string
	for {
		r, err := docs.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			log.Fatal(err)
		}
		viewable = append(viewable, r.ResourceObjectId)
	}
	sort.Strings(viewable) // the stream's order isn't promised
	fmt.Println("documents anne can view:", viewable)

	people, err := client.LookupSubjects(ctx, &v1.LookupSubjectsRequest{
		Consistency:       after,
		Resource:          obj("document:q3"),
		Permission:        "view",
		SubjectObjectType: "user",
	})
	if err != nil {
		log.Fatal(err)
	}
	var viewers []string
	for {
		r, err := people.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			log.Fatal(err)
		}
		viewers = append(viewers, r.Subject.SubjectObjectId)
	}
	sort.Strings(viewers)
	fmt.Println("people who can view q3:", viewers)

	deleted, err := client.DeleteRelationships(ctx, &v1.DeleteRelationshipsRequest{
		RelationshipFilter: &v1.RelationshipFilter{
			ResourceType:       "folder",
			OptionalResourceId: "budget",
			OptionalRelation:   "viewer",
		},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("removed anne from the budget folder")
	can(&v1.Consistency{Requirement: &v1.Consistency_AtLeastAsFresh{AtLeastAsFresh: deleted.DeletedAt}},
		"user:anne", "view", "document:q3")
}
