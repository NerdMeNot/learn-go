package main

import (
	"context"
	"fmt"
	"log"

	"github.com/open-policy-agent/opa/v1/rego"
)

// A "let everyone in except banned people" policy, with a typo in the second rule.
const policy = `
package gate

allow if not banned

banned if input.user.baned == true
`

func main() {
	ctx := context.Background()
	query, err := rego.New(
		rego.Query("data.gate.allow"),
		rego.Module("gate.rego", policy),
	).PrepareForEval(ctx)
	if err != nil {
		log.Fatal(err)
	}

	for _, user := range []map[string]any{
		{"name": "ann", "banned": false},
		{"name": "mallory", "banned": true},
	} {
		rs, err := query.Eval(ctx, rego.EvalInput(map[string]any{"user": user}))
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("%-8s allowed=%v\n", user["name"], rs.Allowed())
	}
}
