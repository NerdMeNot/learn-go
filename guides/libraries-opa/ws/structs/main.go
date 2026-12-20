package main

import (
	"context"
	"fmt"
	"log"

	"github.com/open-policy-agent/opa/v1/rego"
)

const policy = `
package docs

default allow := false

allow if input.user.role == "admin"
`

type User struct {
	Name string
	Role string
}

type TaggedUser struct {
	Name string `json:"name"`
	Role string `json:"role"`
}

func ask(ctx context.Context, input any) bool {
	rs, err := rego.New(
		rego.Query("data.docs.allow"),
		rego.Module("docs.rego", policy),
		rego.Input(map[string]any{"user": input}),
	).Eval(ctx)
	if err != nil {
		log.Fatal(err)
	}
	return rs.Allowed()
}

func main() {
	ctx := context.Background()
	fmt.Println("plain struct: ", ask(ctx, User{Name: "ann", Role: "admin"}))
	fmt.Println("tagged struct:", ask(ctx, TaggedUser{Name: "ann", Role: "admin"}))
}
