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

	"example.com/gqlapp/app/graph"
)

// ask sends one GraphQL query to the server and prints the answer.
func ask(url, query string) {
	body, _ := json.Marshal(map[string]string{"query": query})
	resp, err := http.Post(url, "application/json", bytes.NewReader(body))
	if err != nil {
		log.Fatal(err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	var pretty bytes.Buffer
	json.Indent(&pretty, raw, "", "  ")
	fmt.Printf("%s\n-> HTTP %d\n%s\n\n", query, resp.StatusCode, pretty.String())
}

func main() {
	srv := handler.New(graph.NewExecutableSchema(graph.Config{Resolvers: graph.NewResolver()}))
	srv.AddTransport(transport.POST{})
	srv.Use(extension.Introspection{})

	ts := httptest.NewServer(srv)
	defer ts.Close()

	ask(ts.URL, `{ book(id: "b2") { title author { name } } }`)
	ask(ts.URL, `{ __type(name: "Book") { description fields { name description } } }`)
}
