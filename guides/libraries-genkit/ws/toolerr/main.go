package main

import (
	"context"
	"errors"
	"fmt"
	"log"

	"github.com/firebase/genkit/go/ai"
	"github.com/firebase/genkit/go/ai/tool"
	"github.com/firebase/genkit/go/genkit"
	"github.com/firebase/genkit/go/plugins/ollama"

	"example.com/genkitdemo/standin"
)

type CityInput struct {
	City string `json:"city"`
}

var errNoSuchCity = errors.New(`no such city "Pariss"`)

func main() {
	log.SetFlags(0)
	ctx := context.Background()

	// The stand-in misspells the city, and corrects itself if, and only if, it is
	// told about the mistake.
	srv := standin.New(func(n int, req standin.Request) standin.Reply {
		if req.Last().Role == "tool" {
			return standin.Reply{Text: "Sorry, I misspelled it. Paris is sunny."}
		}
		name := req.Tools[0].Function.Name
		return standin.Reply{Calls: []standin.Call{{Name: name, Args: map[string]any{"city": "Pariss"}}}}
	})
	defer srv.Close()

	o := &ollama.Ollama{ServerAddress: srv.URL}
	g := genkit.Init(ctx, genkit.WithPlugins(o))
	model := o.DefineModel(g, ollama.ModelDefinition{Name: "llama3.1", Type: "chat"}, nil)

	plain := genkit.DefineTool(g, "plain", "Gets the weather for a city",
		func(ctx *ai.ToolContext, in CityInput) (string, error) {
			return "", errNoSuchCity
		})
	soft := genkit.DefineTool(g, "soft", "Gets the weather for a city",
		func(ctx *ai.ToolContext, in CityInput) (string, error) {
			return "", tool.Fail(ctx, errNoSuchCity)
		})

	for _, t := range []ai.Tool{plain, soft} {
		before := srv.Count()
		text, err := genkit.GenerateText(ctx, g,
			ai.WithModel(model),
			ai.WithPrompt("Weather in Paris?"),
			ai.WithTools(t),
		)
		fmt.Printf("tool %q returns its error\n", t.Name())
		fmt.Printf("  model requests: %d\n  text:  %q\n  error: %v\n\n", srv.Count()-before, text, err)
	}
}
