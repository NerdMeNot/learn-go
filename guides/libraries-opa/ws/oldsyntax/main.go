package main

import (
	"context"
	"fmt"

	regov0 "github.com/open-policy-agent/opa/rego"
	"github.com/open-policy-agent/opa/v1/rego"
)

// This is how most Rego written before OPA 1.0 looks: no "if" before the body.
const policy = `
package docs

default allow = false

allow {
	input.user == "ann"
}
`

func main() {
	ctx := context.Background()

	_, err := rego.New(
		rego.Query("data.docs.allow"),
		rego.Module("docs.rego", policy),
	).PrepareForEval(ctx)
	fmt.Println("opa/v1/rego:")
	fmt.Println(err)

	rs, err := regov0.New(
		regov0.Query("data.docs.allow"),
		regov0.Module("docs.rego", policy),
		regov0.Input(map[string]any{"user": "ann"}),
	).Eval(ctx)
	fmt.Println()
	fmt.Println("opa/rego:", rs.Allowed(), err)
}
