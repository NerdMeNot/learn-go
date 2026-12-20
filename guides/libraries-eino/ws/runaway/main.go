package main

import (
	"context"
	"fmt"

	"github.com/cloudwego/eino/adk"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/components/tool/utils"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"

	"example.com/eino/fake"
)

type Query struct {
	Q string `json:"q"`
}

func newRunner(ctx context.Context) *adk.Runner {
	search, err := utils.InferTool("search", "Search the docs",
		func(ctx context.Context, in Query) (string, error) { return "no results", nil })
	if err != nil {
		panic(err)
	}
	// A model that never makes up its mind: it asks for the tool every time.
	stuck := &fake.Model{Script: func(history []*schema.Message, tools []*schema.ToolInfo) *schema.Message {
		return fake.Call(fmt.Sprintf("call_%d", len(history)), "search", `{"q":"again"}`)
	}}
	agent, err := adk.NewChatModelAgent(ctx, &adk.ChatModelAgentConfig{
		Name:          "searcher",
		Description:   "Searches",
		Model:         stuck,
		MaxIterations: 3,
		ToolsConfig: adk.ToolsConfig{
			ToolsNodeConfig: compose.ToolsNodeConfig{Tools: []tool.BaseTool{search}},
		},
	})
	if err != nil {
		panic(err)
	}
	return adk.NewRunner(ctx, adk.RunnerConfig{Agent: agent})
}

func main() {
	ctx := context.Background()

	// Loop one: print what the agent says, the way the README does.
	fmt.Println("loop one, reading only the output:")
	iter := newRunner(ctx).Query(ctx, "find the answer")
	answer := ""
	for {
		event, ok := iter.Next()
		if !ok {
			break
		}
		if event.Output == nil {
			continue
		}
		msg := event.Output.MessageOutput.Message
		fmt.Printf("  %s: %q\n", msg.Role, msg.Content)
		if msg.Role == schema.Assistant && len(msg.ToolCalls) == 0 {
			answer = msg.Content
		}
	}
	fmt.Printf("  final answer: %q\n", answer)

	// Loop two: the same run, also looking at event.Err.
	fmt.Println("loop two, also checking event.Err:")
	iter = newRunner(ctx).Query(ctx, "find the answer")
	for {
		event, ok := iter.Next()
		if !ok {
			break
		}
		if event.Err != nil {
			fmt.Println("  error:", event.Err)
			break
		}
	}
}
