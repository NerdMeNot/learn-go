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

func run(name string, opts ...agents.Option) {
	// The model answers correctly, but not in the Thought/Action/Final Answer format.
	srv := standin.New("391", "Final Answer: 391")
	defer srv.Close()
	llm, _ := openai.New(openai.WithBaseURL(srv.URL), openai.WithToken("stand-in"), openai.WithModel("stand-in"))
	agent := agents.NewOneShotAgent(llm, []tools.Tool{tools.Calculator{}})
	executor := agents.NewExecutor(agent, opts...)

	answer, err := chains.Run(context.Background(), executor, "What is 17 times 23?")
	fmt.Printf("%s: answer=%q err=%v requests=%d\n", name, answer, err, len(srv.Seen()))
}

func main() {
	run("default")
	run("with handler", agents.WithParserErrorHandler(agents.NewParserErrorHandler(nil)))
}
