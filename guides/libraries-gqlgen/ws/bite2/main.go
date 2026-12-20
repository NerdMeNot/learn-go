package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"

	"github.com/99designs/gqlgen/graphql"
	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/transport"
	"github.com/vektah/gqlparser/v2/gqlerror"

	"example.com/gqlapp/bite2/graph"
)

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
	log.SetFlags(0)

	srv := handler.New(graph.NewExecutableSchema(graph.Config{Resolvers: &graph.Resolver{}}))
	srv.AddTransport(transport.POST{})

	ts := httptest.NewServer(srv)
	defer ts.Close()

	ask(ts.URL, `{ books { title author { name } } }`)
	ask(ts.URL, `{ books { title editor { name } } }`)

	// The same server, with a presenter that keeps the details to itself.
	quiet := handler.New(graph.NewExecutableSchema(graph.Config{Resolvers: &graph.Resolver{}}))
	quiet.AddTransport(transport.POST{})
	quiet.SetErrorPresenter(func(ctx context.Context, err error) *gqlerror.Error {
		log.Printf("resolver failed: %v", err)
		gqlErr := graphql.DefaultErrorPresenter(ctx, err)
		gqlErr.Message = "internal error"
		return gqlErr
	})
	qs := httptest.NewServer(quiet)
	defer qs.Close()

	ask(qs.URL, `{ books { title editor { name } } }`)
}
