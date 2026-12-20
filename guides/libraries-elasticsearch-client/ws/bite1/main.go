// Command bite1 asks for a document that is not there, and for one in an index
// that is not there. The server is a stand-in (see internal/fakees).
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/elastic/go-elasticsearch/v9"

	"example.com/notes/internal/fakees"
)

func main() {
	srv := fakees.New(true)
	defer srv.Close()

	es, err := elasticsearch.NewTypedClient(elasticsearch.Config{Addresses: []string{srv.URL}})
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()

	for _, index := range []string{"notes", "nots"} {
		res, err := es.Get(index, "99").Do(ctx)
		fmt.Printf("index %-5s err=%v found=%v\n", index, err, res.Found)
	}
}
