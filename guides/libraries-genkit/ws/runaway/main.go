package main

import (
	"context"
	"errors"
	"fmt"
	"log"

	"github.com/firebase/genkit/go/ai"
	"github.com/firebase/genkit/go/genkit"
	"github.com/firebase/genkit/go/plugins/ollama"

	"example.com/genkitdemo/standin"
)

type CityInput struct {
	City string `json:"city"`
}

func main() {
	log.SetFlags(0)
	ctx := context.Background()

	// A model that never stops asking for the tool.
	srv := standin.New(func(n int, req standin.Request) standin.Reply {
		return standin.Reply{Calls: []standin.Call{{Name: "getWeather", Args: map[string]any{"city": "Paris"}}}}
	})
	defer srv.Close()

	o := &ollama.Ollama{ServerAddress: srv.URL}
	g := genkit.Init(ctx, genkit.WithPlugins(o))
	model := o.DefineModel(g, ollama.ModelDefinition{Name: "llama3.1", Type: "chat"}, nil)
	weather := genkit.DefineTool(g, "getWeather", "Gets the weather for a city",
		func(ctx *ai.ToolContext, in CityInput) (string, error) {
			return "Sunny", nil
		})

	for _, turns := range []int{0, 3} {
		before := srv.Count()
		opts := []ai.GenerateOption{ai.WithModel(model), ai.WithPrompt("Weather in Paris?"), ai.WithTools(weather)}
		if turns > 0 {
			opts = append(opts, ai.WithMaxTurns(turns))
		}
		_, err := genkit.GenerateText(ctx, g, opts...)
		fmt.Printf("WithMaxTurns(%d): %d model requests\n  error: %v\n  errors.Is(err, ai.ErrMaxTurnsExceeded): %v\n\n",
			turns, srv.Count()-before, err, errors.Is(err, ai.ErrMaxTurnsExceeded))
	}
}
