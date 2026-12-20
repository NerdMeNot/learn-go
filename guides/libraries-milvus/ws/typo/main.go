package main

import (
	"context"
	"fmt"
	"time"

	"example.com/milvus/fake"
	"github.com/milvus-io/milvus-proto/go-api/v3/milvuspb"
	"github.com/milvus-io/milvus/client/v3/milvusclient"
)

func main() {
	srv, addr, stop := fake.Start()
	defer stop()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cli, err := milvusclient.New(ctx, &milvusclient.ClientConfig{Address: addr})
	if err != nil {
		panic(err)
	}
	defer cli.Close(ctx)

	// The quick setup: an "id" and a "vector" field, nothing else.
	if err := cli.CreateCollection(ctx, milvusclient.SimpleCreateCollectionOptions("notes", 3)); err != nil {
		panic(err)
	}

	// "titel" is a typo, and there is no title field to begin with.
	insert := func(collection string) error {
		_, err := cli.Insert(ctx, milvusclient.NewColumnBasedInsertOption(collection).
			WithVarcharColumn("titel", []string{"first note"}).
			WithFloatVectorColumn("vector", 3, [][]float32{{1, 0, 0}}))
		return err
	}
	fmt.Println("Insert returned:", insert("notes"))

	req := srv.Requests("Insert")[0].(*milvuspb.InsertRequest)
	for _, fd := range req.GetFieldsData() {
		fmt.Printf("sent field %q  type=%v  dynamic=%v", fd.GetFieldName(), fd.GetType(), fd.GetIsDynamic())
		if fd.GetIsDynamic() {
			fmt.Printf("  json=%s", fd.GetScalars().GetJsonData().GetData()[0])
		}
		fmt.Println()
	}

	// The same typo, with dynamic fields switched off.
	strict := milvusclient.SimpleCreateCollectionOptions("strict_notes", 3).WithDynamicSchema(false)
	if err := cli.CreateCollection(ctx, strict); err != nil {
		panic(err)
	}
	fmt.Println()
	fmt.Println("With WithDynamicSchema(false), Insert returned:", insert("strict_notes"))
}
