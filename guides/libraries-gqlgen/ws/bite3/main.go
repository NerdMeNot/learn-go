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

	"example.com/gqlapp/bite3/graph"
)

// nest builds a query that goes books, author, books, author... n levels deep.
func nest(n int) string {
	q := "title"
	for i := n; i >= 1; i-- {
		if i%2 == 1 {
			q = "books { " + q + " }"
		} else {
			q = "author { name " + q + " }"
		}
	}
	return "{ " + q + " }"
}

// post sends one query and returns the HTTP status and the raw answer.
func post(url, query string) (int, []byte) {
	body, _ := json.Marshal(map[string]string{"query": query})
	resp, err := http.Post(url, "application/json", bytes.NewReader(body))
	if err != nil {
		log.Fatal(err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, raw
}

func newServer() *handler.Server {
	srv := handler.New(graph.NewExecutableSchema(graph.Config{Resolvers: graph.NewResolver()}))
	srv.AddTransport(transport.POST{})
	return srv
}

// try sends a query n levels deep and says what came back.
func try(url string, n int) {
	q := nest(n)
	status, raw := post(url, q)
	fmt.Printf("  %d levels: query %3d bytes -> HTTP %d, answer %5d bytes", n, len(q), status, len(raw))
	if len(raw) < 200 {
		fmt.Printf("\n    %s", raw)
	}
	fmt.Println()
}

func main() {
	open := httptest.NewServer(newServer())
	defer open.Close()

	fmt.Println("No limit:")
	for _, n := range []int{1, 3, 5, 7, 9} {
		try(open.URL, n)
	}

	limited := newServer()
	limited.Use(extension.FixedComplexityLimit(10))
	guarded := httptest.NewServer(limited)
	defer guarded.Close()

	fmt.Println("\nWith FixedComplexityLimit(10):")
	for _, n := range []int{5, 7, 9} {
		try(guarded.URL, n)
	}
}
