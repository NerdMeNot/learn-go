package main

import (
	"context"
	"fmt"
	"log"

	"github.com/open-policy-agent/opa/v1/rego"
	"github.com/open-policy-agent/opa/v1/storage/inmem"
)

const policy = `
package docs

default allow := false

# Anyone on the document's team may read it.
allow if {
	input.action == "read"
	input.user in data.teams[input.doc.team]
}

# Only the owner may delete it.
allow if {
	input.action == "delete"
	input.user == input.doc.owner
}
`

func main() {
	ctx := context.Background()

	// Who is on which team. This is "data": facts the policy looks things up in.
	store := inmem.NewFromObject(map[string]any{
		"teams": map[string]any{
			"billing": []any{"ann", "bob"},
			"ops":     []any{"cy"},
		},
	})

	// Compile the policy once.
	query, err := rego.New(
		rego.Query("data.docs.allow"),
		rego.Module("docs.rego", policy),
		rego.Store(store),
	).PrepareForEval(ctx)
	if err != nil {
		log.Fatal(err)
	}

	doc := map[string]any{"team": "billing", "owner": "bob"}
	asks := []struct{ user, action string }{
		{"ann", "read"},
		{"cy", "read"},
		{"ann", "delete"},
		{"bob", "delete"},
		{"ann", "rename"},
	}

	// Ask it five questions.
	for _, a := range asks {
		rs, err := query.Eval(ctx, rego.EvalInput(map[string]any{
			"user": a.user, "action": a.action, "doc": doc,
		}))
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("%-4s %-7s allowed=%v\n", a.user, a.action, rs.Allowed())
	}
}
