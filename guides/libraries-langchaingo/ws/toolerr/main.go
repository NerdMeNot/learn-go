package main

import (
	"context"
	"errors"
	"fmt"

	"example.com/lcg/standin"
	"github.com/tmc/langchaingo/agents"
	"github.com/tmc/langchaingo/chains"
	"github.com/tmc/langchaingo/llms/openai"
	"github.com/tmc/langchaingo/tools"
)

// lookup is a tool whose backend is down.
type lookup struct{ asText bool }

func (lookup) Name() string        { return "lookup" }
func (lookup) Description() string { return "Finds a customer by name." }
func (l lookup) Call(ctx context.Context, input string) (string, error) {
	err := errors.New("database is down")
	if l.asText {
		return "error: " + err.Error(), nil
	}
	return "", err
}

func run(name string, t tools.Tool) {
	srv := standin.New(
		"Thought: look the customer up.\nAction: lookup\nAction Input: Ada",
		"Thought: the lookup failed.\nFinal Answer: I could not look Ada up because the database is down.",
	)
	defer srv.Close()
	llm, _ := openai.New(openai.WithBaseURL(srv.URL), openai.WithToken("stand-in"), openai.WithModel("stand-in"))
	executor := agents.NewExecutor(agents.NewOneShotAgent(llm, []tools.Tool{t}))

	answer, err := chains.Run(context.Background(), executor, "Who is Ada?")
	fmt.Printf("%s: answer=%q err=%v requests=%d\n", name, answer, err, len(srv.Seen()))
}

func main() {
	run("returns the error", lookup{})
	run("returns it as text", lookup{asText: true})
}
