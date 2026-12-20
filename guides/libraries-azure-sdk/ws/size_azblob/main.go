package main

import (
	"fmt"

	"github.com/Azure/azure-sdk-for-go/sdk/storage/azblob"
)

func main() {
	client, err := azblob.NewClientWithNoCredential("http://127.0.0.1:1/devstoreaccount1", nil)
	fmt.Println(client.URL(), err)
}
