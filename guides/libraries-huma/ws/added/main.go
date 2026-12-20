// Add a field to a request body, and see what happens to a client that doesn't
// know about it yet. The second route is the same thing with the field made optional.
package main

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"

	"example.com/shelf/probe"
)

type OrderV2 struct {
	Item     string `json:"item"`
	Quantity int    `json:"quantity"`
	Currency string `json:"currency"` // added last week
}

type OrderFixed struct {
	Item     string `json:"item"`
	Quantity int    `json:"quantity"`
	Currency string `json:"currency,omitempty" default:"USD"`
}

type Receipt struct {
	Body struct {
		Summary string `json:"summary"`
	}
}

func main() {
	mux := http.NewServeMux()
	api := humago.New(mux, huma.DefaultConfig("Orders", "1.0.0"))

	huma.Post(api, "/orders", func(ctx context.Context, in *struct{ Body OrderV2 }) (*Receipt, error) {
		r := &Receipt{}
		r.Body.Summary = in.Body.Item + " in " + in.Body.Currency
		return r, nil
	})
	huma.Post(api, "/orders-fixed", func(ctx context.Context, in *struct{ Body OrderFixed }) (*Receipt, error) {
		r := &Receipt{}
		r.Body.Summary = in.Body.Item + " in " + in.Body.Currency
		return r, nil
	})

	old := `{"item":"tea","quantity":2}`
	probe.Do(mux, "POST", "/orders", old)
	probe.Do(mux, "POST", "/orders-fixed", old)
	// A client that sends a field the server has never heard of.
	probe.Do(mux, "POST", "/orders-fixed", `{"item":"tea","quantity":2,"gift":true}`)
}
