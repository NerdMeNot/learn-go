// The smallest program that embeds the OpenFGA server, to see what it pulls in.
package main

import (
	"fmt"
	"log"

	"github.com/openfga/openfga/pkg/server"
	"github.com/openfga/openfga/pkg/storage/memory"
)

func main() {
	ds := memory.New()
	defer ds.Close()
	fga, err := server.NewServerWithOpts(server.WithDatastore(ds))
	if err != nil {
		log.Fatal(err)
	}
	defer fga.Close()
	fmt.Println("server started")
}
