package main

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/firebase/genkit/go/ai"
	"github.com/firebase/genkit/go/genkit"
	"github.com/firebase/genkit/go/plugins/ollama"

	"example.com/genkitdemo/standin"
)

type WeatherInput struct {
	City string `json:"city"`
}

func main() {
	log.SetFlags(0)
	ctx := context.Background()

	// A stand-in for a model server, so this runs with no account, key or GPU.
	// First it asks for the weather tool, then it answers from what the tool said.
	srv := standin.New(func(n int, req standin.Request) standin.Reply {
		if n == 1 {
			return standin.Reply{Calls: []standin.Call{{Name: "getWeather", Args: map[string]any{"city": "Paris"}}}}
		}
		return standin.Reply{Text: "The tool says " + strings.Trim(req.Last().Content, `"`) + ", so no umbrella."}
	})
	defer srv.Close()

	// Against a real model you would use a provider plugin such as googlegenai.GoogleAI.
	o := &ollama.Ollama{ServerAddress: srv.URL}
	g := genkit.Init(ctx, genkit.WithPlugins(o))
	model := o.DefineModel(g, ollama.ModelDefinition{Name: "llama3.1", Type: "chat"}, nil)

	weather := genkit.DefineTool(g, "getWeather", "Gets the current weather for a city",
		func(ctx *ai.ToolContext, in WeatherInput) (string, error) {
			return "Sunny, 25°C in " + in.City, nil
		})

	advice := genkit.DefineFlow(g, "weatherAdvice", func(ctx context.Context, question string) (string, error) {
		return genkit.GenerateText(ctx, g,
			ai.WithModel(model),
			ai.WithPrompt(question),
			ai.WithTools(weather),
		)
	})

	answer, err := advice.Run(ctx, "Do I need an umbrella in Paris?")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("answer:", answer)

	fmt.Println()
	fmt.Println("what the server saw:")
	for i, req := range srv.Seen() {
		fmt.Printf("request %d, tools offered: %d\n", i+1, len(req.Tools))
		for _, m := range req.Messages {
			fmt.Printf("  %-9s %s\n", m.Role, m.Content)
			for _, c := range m.ToolCalls {
				fmt.Printf("  %-9s call %s %s\n", m.Role, c.Function.Name, c.Function.Arguments)
			}
		}
	}
	fmt.Println()
	fmt.Println("the tool, as the model was told about it:")
	t := srv.Seen()[0].Tools[0].Function
	fmt.Println(t.Name, "-", t.Description)
	fmt.Println(string(t.Parameters))
}
