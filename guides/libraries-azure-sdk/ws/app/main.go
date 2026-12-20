package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore"
	"github.com/Azure/azure-sdk-for-go/sdk/azcore/to"
	"github.com/Azure/azure-sdk-for-go/sdk/storage/azblob"
	"github.com/Azure/azure-sdk-for-go/sdk/storage/azblob/bloberror"

	"example.com/app/fakeblob"
)

func main() {
	ctx := context.Background()

	// A stand-in for Blob Storage, so this runs with no Azure account.
	fake := fakeblob.New()
	defer fake.Close()

	// A real program would use azblob.NewClient(serviceURL, credential, nil).
	client, err := azblob.NewClientWithNoCredential(fake.URL, nil)
	if err != nil {
		log.Fatal(err)
	}

	_, err = client.UploadBuffer(ctx, "reports", "hello.txt", []byte("hello from Go"), nil)
	if err != nil {
		log.Fatal(err)
	}

	pager := client.NewListBlobsFlatPager("reports", &azblob.ListBlobsFlatOptions{
		MaxResults: to.Ptr(int32(10)),
	})
	for pager.More() {
		page, err := pager.NextPage(ctx)
		if err != nil {
			log.Fatal(err)
		}
		for _, item := range page.Segment.BlobItems {
			fmt.Printf("blob: %s (%d bytes)\n", *item.Name, *item.Properties.ContentLength)
		}
	}

	resp, err := client.DownloadStream(ctx, "reports", "hello.txt", nil)
	if err != nil {
		log.Fatal(err)
	}
	data, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	fmt.Printf("downloaded: %q\n\n", data)

	_, err = client.DownloadStream(ctx, "reports", "nope.txt", nil)
	fmt.Println("is it BlobNotFound?", bloberror.HasCode(err, bloberror.BlobNotFound))
	var respErr *azcore.ResponseError
	if errors.As(err, &respErr) {
		fmt.Println("status:", respErr.StatusCode, "code:", respErr.ErrorCode)
	}
	fmt.Println(err)

	fmt.Println("\nwhat went over the wire:")
	for _, line := range fake.Requests {
		fmt.Println(" ", line)
	}
	fmt.Println("User-Agent:", fake.UserAgent)
}
