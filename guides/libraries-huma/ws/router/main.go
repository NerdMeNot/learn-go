// The same handler on two routers. Only the line that builds the API changes.
package main

import (
	"context"
	"fmt"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humachi"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
	"github.com/go-chi/chi/v5"

	"example.com/shelf/probe"
)

type Hello struct {
	Body struct {
		Message string `json:"message"`
	}
}

func register(api huma.API) {
	huma.Get(api, "/hello/{name}", func(ctx context.Context, in *struct {
		Name string `path:"name" maxLength:"10"`
	}) (*Hello, error) {
		out := &Hello{}
		out.Body.Message = "Hello, " + in.Name + "!"
		return out, nil
	})
}

func main() {
	std := http.NewServeMux()
	register(humago.New(std, huma.DefaultConfig("Hello", "1.0.0")))

	r := chi.NewMux()
	register(humachi.New(r, huma.DefaultConfig("Hello", "1.0.0")))

	fmt.Println("== net/http ServeMux")
	probe.Do(std, "GET", "/hello/gopher", "")
	probe.Do(std, "GET", "/hello/gopher-with-a-very-long-name", "")
	fmt.Println("== chi")
	probe.Do(r, "GET", "/hello/gopher", "")
	probe.Do(r, "GET", "/hello/gopher-with-a-very-long-name", "")
}
