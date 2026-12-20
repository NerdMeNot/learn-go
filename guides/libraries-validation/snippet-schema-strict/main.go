// Two defaults that decide what a schema check lets through: "format" is not checked
// unless asked, and invopop/jsonschema forbids properties the struct does not have.
package main

import (
	"bytes"
	"fmt"
	"strings"

	validator "github.com/santhosh-tekuri/jsonschema/v6"
)

const schema = `{
  "$schema": "https://json-schema.org/draft/2020-12/schema",
  "type": "object",
  "properties": {"email": {"type": "string", "format": "email"}},
  "required": ["email"],
  "additionalProperties": false
}`

func compile(assertFormat bool) *validator.Schema {
	doc, err := validator.UnmarshalJSON(strings.NewReader(schema))
	if err != nil {
		panic(err)
	}
	c := validator.NewCompiler()
	if assertFormat {
		c.AssertFormat()
	}
	if err := c.AddResource("https://example.com/s.json", doc); err != nil {
		panic(err)
	}
	return c.MustCompile("https://example.com/s.json")
}

func check(label string, sch *validator.Schema, body string) {
	inst, err := validator.UnmarshalJSON(bytes.NewReader([]byte(body)))
	if err != nil {
		panic(err)
	}
	result := "ok"
	if err := sch.Validate(inst); err != nil {
		result = strings.ReplaceAll(err.Error(), "\n", " | ")
	}
	fmt.Printf("%-24s %-42s %s\n", label, body, result)
}

func main() {
	plain, asserting := compile(false), compile(true)
	check("default compiler", plain, `{"email":"ada-at-example.com"}`)
	check("with AssertFormat()", asserting, `{"email":"ada-at-example.com"}`)
	check("an extra property", asserting, `{"email":"ada@example.com","plan":"pro"}`)
}
