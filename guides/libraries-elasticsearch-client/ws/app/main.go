// Command app indexes two notes and searches them with the typed client.
// The server is a stand-in (see internal/fakees), not Elasticsearch.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/elastic/go-elasticsearch/v9"
	"github.com/elastic/go-elasticsearch/v9/typedapi/core/search"
	"github.com/elastic/go-elasticsearch/v9/typedapi/types"

	"example.com/notes/internal/fakees"
)

type Note struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

func main() {
	srv := fakees.New(true)
	defer srv.Close()

	es, err := elasticsearch.NewTypedClient(elasticsearch.Config{Addresses: []string{srv.URL}})
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()

	notes := []struct {
		ID   string
		Note Note
	}{
		{"1", Note{"Coffee", "The good beans live on the top shelf."}},
		{"2", Note{"Tea", "Kettle first, then the tin with the blue lid."}},
	}
	for _, n := range notes {
		res, err := es.Index("notes").Id(n.ID).Document(n.Note).Do(ctx)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println("index", res.Id_, res.Result)
	}

	got, err := es.Get("notes", "1").Do(ctx)
	if err != nil {
		log.Fatal(err)
	}
	var n Note
	if err := json.Unmarshal(got.Source_, &n); err != nil {
		log.Fatal(err)
	}
	fmt.Println("get", got.Id_, n.Title)

	found, err := es.Search().Index("notes").Request(&search.Request{
		Query: &types.Query{
			Match: map[string]types.MatchQuery{"body": {Query: "kettle"}},
		},
	}).Do(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("search hits:", found.Hits.Total.Value)
	for _, h := range found.Hits.Hits {
		json.Unmarshal(h.Source_, &n)
		fmt.Println(" ", *h.Id_, n.Title)
	}
}
