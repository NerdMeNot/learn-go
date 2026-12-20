// JSON Schema: invopop/jsonschema writes the schema from the struct, and
// santhosh-tekuri/jsonschema checks each request body against it, before decoding.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sort"

	"github.com/invopop/jsonschema"
	validator "github.com/santhosh-tekuri/jsonschema/v6"
)

type Signup struct {
	Email string   `json:"email" jsonschema:"format=email"`
	Name  string   `json:"name" jsonschema:"minLength=1,maxLength=50"`
	Age   int      `json:"age" jsonschema:"minimum=13,maximum=130"`
	Tags  []string `json:"tags,omitempty" jsonschema:"maxItems=5"`
}

// JSONSchemaExtend adds what the tags cannot say: on a slice, they describe the array,
// so the rule for each tag goes on "items" here.
func (Signup) JSONSchemaExtend(s *jsonschema.Schema) {
	tags, _ := s.Properties.Get("tags")
	minLen, maxLen := uint64(1), uint64(20)
	tags.Items.MinLength, tags.Items.MaxLength = &minLen, &maxLen
}

// schemaJSON is the schema invopop/jsonschema reflects from Signup.
func schemaJSON() []byte {
	r := &jsonschema.Reflector{DoNotReference: true}
	b, err := json.MarshalIndent(r.Reflect(&Signup{}), "", "  ")
	if err != nil {
		panic(err)
	}
	return b
}

func compile(schema []byte) *validator.Schema {
	doc, err := validator.UnmarshalJSON(bytes.NewReader(schema))
	if err != nil {
		panic(err)
	}
	c := validator.NewCompiler()
	c.AssertFormat() // check "format": "email" (draft 2020-12 only annotates it by default)
	if err := c.AddResource("https://example.com/signup.json", doc); err != nil {
		panic(err)
	}
	return c.MustCompile("https://example.com/signup.json")
}

func main() {
	if len(os.Args) > 1 && os.Args[1] == "schema" {
		fmt.Println(string(schemaJSON()))
		return
	}
	sch := compile(schemaJSON())
	demo(func(body []byte) []string {
		inst, err := validator.UnmarshalJSON(bytes.NewReader(body))
		if err != nil {
			return []string{"bad JSON: " + err.Error()}
		}
		var verr *validator.ValidationError
		if err := sch.Validate(inst); errors.As(err, &verr) {
			// BasicOutput is a flat list: one unit per broken keyword.
			var out []string
			for _, u := range verr.BasicOutput().Errors {
				at := u.InstanceLocation // a JSON Pointer; "" is the whole body
				if at == "" {
					at = "(body)"
				}
				out = append(out, fmt.Sprintf("%s: %s", at, u.Error))
			}
			sort.Strings(out) // the order of the units changes from run to run
			return out
		} else if err != nil {
			return []string{err.Error()}
		}
		return nil
	})
}
