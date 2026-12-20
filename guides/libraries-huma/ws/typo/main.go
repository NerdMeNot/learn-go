// Two copies of the same input type. The second one has its tags spelled
// the way Huma spells them; the first has two typos. Same requests to both.
// Then a typo in a tag's value instead of its name.
package main

import (
	"context"
	"fmt"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"

	"example.com/shelf/probe"
)

type Typos struct {
	Title  string `json:"title" minLenght:"1"`
	Rating int    `json:"rating" max:"5"`
}

type Spelled struct {
	Title  string `json:"title" minLength:"1"`
	Rating int    `json:"rating" maximum:"5"`
}

type OK struct {
	Body struct {
		Message string `json:"message"`
	}
}

func accept(ctx context.Context, in *struct{ Body Typos }) (*OK, error) {
	out := &OK{}
	out.Body.Message = "saved"
	return out, nil
}

func acceptSpelled(ctx context.Context, in *struct{ Body Spelled }) (*OK, error) {
	out := &OK{}
	out.Body.Message = "saved"
	return out, nil
}

type BadValue struct {
	Rating int `json:"rating" maximum:"five"`
}

func registerBadValue(api huma.API) {
	defer func() {
		fmt.Println("registering a bad value panicked:", recover())
	}()
	huma.Post(api, "/bad-value", func(ctx context.Context, in *struct{ Body BadValue }) (*OK, error) {
		return &OK{}, nil
	})
}

func main() {
	mux := http.NewServeMux()
	api := humago.New(mux, huma.DefaultConfig("Tags", "1.0.0"))
	huma.Post(api, "/typos", accept)
	huma.Post(api, "/spelled", acceptSpelled)

	bad := `{"title":"","rating":99}`
	probe.Do(mux, "POST", "/typos", bad)
	probe.Do(mux, "POST", "/spelled", bad)

	registerBadValue(api)
}
