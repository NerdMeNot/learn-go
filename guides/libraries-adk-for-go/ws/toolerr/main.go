package main

import (
	"context"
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

type account struct {
	Plan string `json:"plan"`
}

func main() {
	ctx := context.Background()

	// This tool fails the way real database code does: the error text says
	// where it was connecting.
	lookup, err := functiontool.New(functiontool.Config{
		Name:        "lookup_account",
		Description: "Finds the customer's account.",
	}, func(ctx agent.Context, _ noArgs) (account, error) {
		return account{}, fmt.Errorf("connect to postgres://app:hunter2@db.internal:5432/accounts: connection refused")
	})
	if err != nil {
		log.Fatal(err)
	}

	// This one panics, with a secret in the panic message.
	orders, err := functiontool.New(functiontool.Config{
		Name:        "lookup_orders",
		Description: "Finds the customer's orders.",
	}, func(ctx agent.Context, _ noArgs) (account, error) {
		panic("bad row: api_key=hunter2")
	})
	if err != nil {
		log.Fatal(err)
	}

	// The stand-in model calls each tool in turn, and prints what each tool
	// sent back to it.
	var llm *standin.Model
	llm = &standin.Model{Reply: func(req *model.LLMRequest) *genai.Content {
		if res, ok := standin.ToolResult(req); ok {
			fmt.Printf("the model was told: %v\n", res)
		}
		switch llm.Calls() {
		case 1:
			return standin.Call("lookup_account", nil)
		case 2:
			return standin.Call("lookup_orders", nil)
		}
		return standin.Say("Sorry, I couldn't look that up.")
	}}

	support, err := llmagent.New(llmagent.Config{
		Name:  "support",
		Model: llm,
		Tools: []tool.Tool{lookup, orders},
	})
	if err != nil {
		log.Fatal(err)
	}

	r, err := runner.NewInMemory("support-app", support)
	if err != nil {
		log.Fatal(err)
	}
	msg := genai.NewContentFromText("What plan am I on?", genai.RoleUser)
	for ev, err := range r.Run(ctx, "sam", "chat-1", msg, agent.RunConfig{}) {
		if err != nil {
			log.Fatal("run failed: ", err)
		}
		if ev.IsFinalResponse() {
			fmt.Printf("the user sees: %q\n", ev.Content.Parts[0].Text)
		}
	}
}
