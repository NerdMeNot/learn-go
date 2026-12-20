package main

import (
	"context"
	"fmt"
	"log"

	"example.com/lcg/standin"
	"github.com/tmc/langchaingo/agents"
	"github.com/tmc/langchaingo/chains"
	"github.com/tmc/langchaingo/llms/openai"
	"github.com/tmc/langchaingo/tools"
)

func main() {
	// A stand-in for the model: it says what a model following the prompt would say.
	srv := standin.New(
		"Thought: I should multiply these.\nAction: calculator\nAction Input: 17 * 23",
		"Thought: I now know the final answer\nFinal Answer: 17 times 23 is 391.",
	)
	defer srv.Close()

	llm, err := openai.New(
		openai.WithBaseURL(srv.URL),
		openai.WithToken("stand-in"),
		openai.WithModel("stand-in"),
	)
	if err != nil {
		log.Fatal(err)
	}

	agent := agents.NewOneShotAgent(llm, []tools.Tool{tools.Calculator{}})
	executor := agents.NewExecutor(agent)

	answer, err := chains.Run(context.Background(), executor, "What is 17 times 23?")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("answer:", answer)

	seen := srv.Seen()
	fmt.Println("requests to the model:", len(seen))
	fmt.Printf("stop words sent: %q\n", seen[0].Stop)
	fmt.Println("--- what the model was sent the second time ---")
	fmt.Println(seen[1].Messages[0].Content)
}
