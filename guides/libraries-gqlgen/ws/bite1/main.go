package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/transport"

	"example.com/gqlapp/bite1/graph"
)

const query = `{ books { title author { name } } }`

// run sends the query once and says how many database queries it took.
func run(label string, db *graph.DB, h http.Handler) {
	ts := httptest.NewServer(h)
	defer ts.Close()

	body, _ := json.Marshal(map[string]string{"query": query})
	resp, err := http.Post(ts.URL, "application/json", bytes.NewReader(body))
	if err != nil {
		log.Fatal(err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)

	var out struct {
		Data struct {
			Books []struct{ Title string } `json:"books"`
		} `json:"data"`
	}
	json.Unmarshal(raw, &out)
	fmt.Printf("%-14s %d books, %d database queries\n", label, len(out.Data.Books), db.Queries.Load())
}

func newServer(db *graph.DB) *handler.Server {
	srv := handler.New(graph.NewExecutableSchema(graph.Config{Resolvers: &graph.Resolver{DB: db}}))
	srv.AddTransport(transport.POST{})
	return srv
}

func main() {
	plain := graph.NewDB()
	run("no loader:", plain, newServer(plain))

	batched := graph.NewDB()
	run("with a loader:", batched, graph.WithLoader(batched, newServer(batched)))
}
