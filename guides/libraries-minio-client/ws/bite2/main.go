package main

import (
	"context"
	"fmt"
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

	// The bucket name has a typo: "reprots".
	n := 0
	for range client.ListObjects(ctx, "reprots", minio.ListObjectsOptions{Recursive: true}) {
		n++
	}
	fmt.Println("ignoring Err:   counted", n, "objects")

	for o := range client.ListObjects(ctx, "reprots", minio.ListObjectsOptions{Recursive: true}) {
		if o.Err != nil {
			fmt.Println("checking Err:  ", minio.ToErrorResponse(o.Err).Code)
		}
	}
}
