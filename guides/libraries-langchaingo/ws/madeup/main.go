package main

import (
	"context"
	"fmt"

	"example.com/lcg/standin"
	"github.com/tmc/langchaingo/agents"
	"github.com/tmc/langchaingo/chains"
	"github.com/tmc/langchaingo/llms/openai"
	"github.com/tmc/langchaingo/tools"
)

// counter is a calculator that tells us whether it was ever called.
type counter struct {
	tools.Calculator
	calls *int
}

func (c counter) Call(ctx context.Context, input string) (string, error) {
	*c.calls++
	return c.Calculator.Call(ctx, input)
}

func main() {
	// A model that doesn't stop at "Observation:". It asks for the calculator,
	// then carries on and writes the calculator's answer itself. It gets it wrong.
	srv := standin.New(
		"Thought: I should multiply these.\nAction: calculator\nAction Input: 17 * 23\n" +
			"Observation: 400\nThought: I now know the final answer\nFinal Answer: 17 times 23 is 400.",
	)
	defer srv.Close()
	llm, _ := openai.New(openai.WithBaseURL(srv.URL), openai.WithToken("stand-in"), openai.WithModel("stand-in"))

	calls := 0
	tool := counter{calls: &calls}
	executor := agents.NewExecutor(agents.NewOneShotAgent(llm, []tools.Tool{tool}))

	answer, err := chains.Run(context.Background(), executor, "What is 17 times 23?")
	fmt.Printf("answer=%q err=%v\n", answer, err)
	fmt.Println("calculator calls:", calls)
	fmt.Println("requests to the model:", len(srv.Seen()))
}
