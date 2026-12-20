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
	"github.com/99designs/gqlgen/graphql/handler/extension"
	"github.com/99designs/gqlgen/graphql/handler/transport"

	"example.com/gqlapp/bite4/graph"
)

const query = `{ __type(name: "Book") { description } }`

func ask(label string, h http.Handler) {
	ts := httptest.NewServer(h)
	defer ts.Close()

	body, _ := json.Marshal(map[string]string{"query": query})
	resp, err := http.Post(ts.URL, "application/json", bytes.NewReader(body))
	if err != nil {
		log.Fatal(err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	fmt.Printf("%s\n  HTTP %d %s\n", label, resp.StatusCode, raw)
}

func main() {
	schema := graph.NewExecutableSchema(graph.Config{Resolvers: &graph.Resolver{}})

	plain := handler.New(schema)
	plain.AddTransport(transport.POST{})
	ask("handler.New and a POST transport:", plain)

	docs := handler.New(schema)
	docs.AddTransport(transport.POST{})
	docs.Use(extension.Introspection{})
	ask("the same, plus extension.Introspection{}:", docs)
}
