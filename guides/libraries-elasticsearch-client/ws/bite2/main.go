// Command bite2 points the client at a server that answers 201 but does not
// send the X-Elastic-Product header. The server is a stand-in (see
// internal/fakees), run twice: once with the header and once without.
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/elastic/go-elasticsearch/v9"

	"example.com/notes/internal/fakees"
)

func main() {
	for _, product := range []bool{true, false} {
		srv := fakees.New(product)

		es, err := elasticsearch.NewTypedClient(elasticsearch.Config{Addresses: []string{srv.URL}})
		if err != nil {
			log.Fatal(err)
		}
		_, err = es.Index("notes").Id("1").Document(map[string]string{"title": "Tea"}).Do(context.Background())
		fmt.Printf("header sent: %-5v err: %v\n", product, err)
		srv.Close()
	}
}
