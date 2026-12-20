package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

func main() {
	ctx := context.Background()
	client, err := minio.New("localhost:9000", &minio.Options{
		Creds:  credentials.NewStaticV4("minioadmin", "minioadmin", ""),
		Secure: false,
	})
	if err != nil {
		log.Fatal(err)
	}

	if err := client.MakeBucket(ctx, "reports", minio.MakeBucketOptions{}); err != nil {
		log.Fatal(err)
	}

	csv := "month,total\nnov,1200\ndec,1850\n"
	info, err := client.PutObject(ctx, "reports", "2026/12.csv",
		strings.NewReader(csv), int64(len(csv)),
		minio.PutObjectOptions{ContentType: "text/csv"})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("stored", info.Key, info.Size, "bytes")

	obj, err := client.GetObject(ctx, "reports", "2026/12.csv", minio.GetObjectOptions{})
	if err != nil {
		log.Fatal(err)
	}
	defer obj.Close()
	body, err := io.ReadAll(obj)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("read back:\n%s", body)

	st, err := client.StatObject(ctx, "reports", "2026/12.csv", minio.StatObjectOptions{})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("type:", st.ContentType, "size:", st.Size)

	// A link anyone can use for a minute, with no keys needed.
	u, err := client.PresignedGetObject(ctx, "reports", "2026/12.csv", time.Minute, nil)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("link path:", u.Path, "| signed:", u.Query().Get("X-Amz-Signature") != "")
	resp, err := http.Get(u.String())
	if err != nil {
		log.Fatal(err)
	}
	defer resp.Body.Close()
	first, _ := io.ReadAll(io.LimitReader(resp.Body, 9))
	fmt.Printf("plain http.Get: %s, starts with %q\n", resp.Status, first)

	for o := range client.ListObjects(ctx, "reports", minio.ListObjectsOptions{Recursive: true}) {
		if o.Err != nil {
			log.Fatal(o.Err)
		}
		fmt.Println("in bucket:", o.Key)
	}

	if err := client.RemoveObject(ctx, "reports", "2026/12.csv", minio.RemoveObjectOptions{}); err != nil {
		log.Fatal(err)
	}
	fmt.Println("removed")
}
