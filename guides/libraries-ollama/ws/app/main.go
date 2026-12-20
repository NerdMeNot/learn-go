// Ask a small model a question through Ollama's Go client. This needs an Ollama server
// on this machine (the client looks at OLLAMA_HOST, and without it at localhost:11434).
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"

	"github.com/ollama/ollama/api"
)

const model = "smollm2:135m"

func main() {
	ctx := context.Background()
	client, err := api.ClientFromEnvironment()
	if err != nil {
		log.Fatal(err)
	}

	// What does the server have?
	installed, err := client.List(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("models installed:", len(installed.Models))

	// Download the model. The callback runs for every progress message,
	// so we only print when the kind of message changes.
	last := ""
	err = client.Pull(ctx, &api.PullRequest{Model: model}, func(p api.ProgressResponse) error {
		kind := p.Status
		if strings.HasPrefix(kind, "pulling ") && kind != "pulling manifest" {
			kind = "pulling layers"
		}
		if kind != last {
			fmt.Println("pull:", kind)
			last = kind
		}
		return nil
	})
	if err != nil {
		log.Fatal(err)
	}

	// Ask it something. The callback runs once per chunk of the answer.
	req := &api.ChatRequest{
		Model:    model,
		Messages: []api.Message{{Role: "user", Content: "Why is the sky blue? Answer in one sentence."}},
		Options:  map[string]any{"temperature": 0, "seed": 1},
	}
	chunks := 0
	fmt.Println("\nanswer:")
	err = client.Chat(ctx, req, func(resp api.ChatResponse) error {
		chunks++
		fmt.Print(resp.Message.Content)
		if resp.Done {
			fmt.Printf("\n\n%d chunks, done reason %q\n", chunks, resp.DoneReason)
		}
		return nil
	})
	if err != nil {
		log.Fatal(err)
	}

	// And a model nobody pulled.
	req.Model = "no-such-model"
	err = client.Chat(ctx, req, func(api.ChatResponse) error { return nil })
	var statusErr api.StatusError
	fmt.Println("\nmissing model:", err)
	fmt.Println("a StatusError:", errors.As(err, &statusErr), "with code", statusErr.StatusCode)
}
