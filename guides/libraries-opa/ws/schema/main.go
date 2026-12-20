package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/open-policy-agent/opa/v1/ast"
	"github.com/open-policy-agent/opa/v1/rego"
)

// The same typo as before.
const policy = `
package gate

allow if not banned

banned if input.user.baned == true
`

// What input may look like: a user with a name and a banned flag, and nothing else.
const inputSchema = `{
  "type": "object",
  "properties": {
    "user": {
      "type": "object",
      "properties": {
        "name": {"type": "string"},
        "banned": {"type": "boolean"}
      },
      "additionalProperties": false
    }
  }
}`

func main() {
	var schema any
	if err := json.Unmarshal([]byte(inputSchema), &schema); err != nil {
		log.Fatal(err)
	}
	schemas := ast.NewSchemaSet()
	schemas.Put(ast.SchemaRootRef, schema)

	_, err := rego.New(
		rego.Query("data.gate.allow"),
		rego.Module("gate.rego", policy),
		rego.Schemas(schemas),
	).PrepareForEval(context.Background())
	fmt.Println(err)
}
