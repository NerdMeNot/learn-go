// A list endpoint with nothing in it, once with a nil slice and once with an
// empty one, and what the generated OpenAPI says about the field.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"

	"example.com/shelf/probe"
)

type TagList struct {
	Body struct {
		Tags []string `json:"tags"`
	}
}

func main() {
	mux := http.NewServeMux()
	api := humago.New(mux, huma.DefaultConfig("Tags", "1.0.0"))

	huma.Get(api, "/nil", func(ctx context.Context, _ *struct{}) (*TagList, error) {
		var tags []string // nothing was ever appended
		out := &TagList{}
		out.Body.Tags = tags
		return out, nil
	})
	huma.Get(api, "/empty", func(ctx context.Context, _ *struct{}) (*TagList, error) {
		out := &TagList{}
		out.Body.Tags = []string{}
		return out, nil
	})

	probe.Do(mux, "GET", "/nil", "")
	probe.Do(mux, "GET", "/empty", "")

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("GET", "/openapi.json", nil))
	var spec struct {
		Components struct {
			Schemas map[string]struct {
				Properties map[string]json.RawMessage `json:"properties"`
			} `json:"schemas"`
		} `json:"components"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &spec); err != nil {
		panic(err)
	}
	for name, s := range spec.Components.Schemas {
		if tags, ok := s.Properties["tags"]; ok {
			fmt.Printf("%s.tags in /openapi.json: %s\n", name, tags)
		}
	}
}
