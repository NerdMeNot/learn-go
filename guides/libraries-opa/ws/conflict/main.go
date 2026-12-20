package main

import (
	"context"
	"fmt"

	"github.com/open-policy-agent/opa/v1/rego"
)

const policy = `
package docs

default level := 0

level := 2 if input.user in {"ann", "bob"}

level := 1 if input.user in {"bob", "cy"}

allow if level >= 1
`

func main() {
	ctx := context.Background()
	query, err := rego.New(
		rego.Query("data.docs.allow"),
		rego.Module("docs.rego", policy),
	).PrepareForEval(ctx)
	if err != nil {
		fmt.Println("compile:", err)
		return
	}

	for _, user := range []string{"ann", "cy", "bob"} {
		rs, err := query.Eval(ctx, rego.EvalInput(map[string]any{"user": user}))
		fmt.Printf("%-4s allowed=%v err=%v\n", user, rs.Allowed(), err)
	}
}
