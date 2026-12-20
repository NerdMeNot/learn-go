package main

import (
	"context"
	"fmt"
	"io"
	"log"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

func main() {
	ctx := context.Background()
	client, err := minio.New("localhost:9000", &minio.Options{
		Creds: credentials.NewStaticV4("minioadmin", "minioadmin", ""),
	})
	if err != nil {
		log.Fatal(err)
	}
	if err := client.MakeBucket(ctx, "empty", minio.MakeBucketOptions{}); err != nil {
		log.Fatal(err)
	}

	obj, err := client.GetObject(ctx, "empty", "no/such/file.csv", minio.GetObjectOptions{})
	fmt.Println("after GetObject: err =", err)

	_, err = io.ReadAll(obj)
	fmt.Println("after ReadAll:   err =", err)
	fmt.Println("error code:", minio.ToErrorResponse(err).Code)
}
