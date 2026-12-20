package main

import (
	"context"
	"errors"
	"fmt"
	"log"

	"google.golang.org/adk/v2/agent"
	"google.golang.org/adk/v2/agent/llmagent"
	"google.golang.org/adk/v2/model"
	"google.golang.org/adk/v2/runner"
	"google.golang.org/adk/v2/tool"
	"google.golang.org/adk/v2/tool/functiontool"
	"google.golang.org/genai"

	"example.com/adkdemo/standin"
)

type noArgs struct{}

type status struct {
	State string `json:"state"`
}

func try(label string, cfg agent.RunConfig) {
	ctx := context.Background()

	check, err := functiontool.New(functiontool.Config{
		Name:        "check_status",
		Description: "Checks whether the job has finished.",
	}, func(ctx agent.Context, _ noArgs) (status, error) {
		return status{State: "still running"}, nil
	})
	if err != nil {
		log.Fatal(err)
	}

	// A model that never settles: whatever it is told, it asks for the tool
	// again. It also notes how many messages each request carried.
	messages := 0
	llm := &standin.Model{Reply: func(req *model.LLMRequest) *genai.Content {
		messages = len(req.Contents)
		return standin.Call("check_status", nil)
	}}

	waiter, err := llmagent.New(llmagent.Config{
		Name:  "waiter",
		Model: llm,
		Tools: []tool.Tool{check},
	})
	if err != nil {
		log.Fatal(err)
	}
	r, err := runner.NewInMemory("wait-app", waiter)
	if err != nil {
		log.Fatal(err)
	}

	events := 0
	var runErr error
	msg := genai.NewContentFromText("Tell me when the job is done.", genai.RoleUser)
	for _, err := range r.Run(ctx, "sam", "chat-1", msg, cfg) {
		if err != nil {
			runErr = err
			break
		}
		events++
	}
	fmt.Printf("%s: %d model calls, %d events, last request carried %d messages\n", label, llm.Calls(), events, messages)
	fmt.Printf("  error: %v (limit error: %v)\n", runErr, errors.Is(runErr, agent.ErrLLMCallsLimitExceeded))
}

func main() {
	try("RunConfig{}", agent.RunConfig{})
	try("MaxLLMCalls: 5", agent.RunConfig{MaxLLMCalls: 5})
}
