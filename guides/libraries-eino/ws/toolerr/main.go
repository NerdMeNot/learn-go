package main

import (
	"context"
	"errors"
	"fmt"

	"github.com/cloudwego/eino/adk"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/components/tool/utils"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"

	"example.com/eino/fake"
)

type City struct {
	Name string `json:"name"`
}

func lookup(ctx context.Context, in City) (string, error) {
	return "", errors.New("no weather station in " + in.Name)
}

// stand-in model: ask for the tool, then repeat whatever the tool said.
var stand = &fake.Model{Script: func(history []*schema.Message, tools []*schema.ToolInfo) *schema.Message {
	last := fake.Last(history)
	if last.Role == schema.Tool {
		return schema.AssistantMessage("The tool said: "+last.Content, nil)
	}
	return fake.Call("call_1", "weather", `{"name":"Atlantis"}`)
}}

func run(ctx context.Context, label string, t tool.BaseTool) {
	agent, err := adk.NewChatModelAgent(ctx, &adk.ChatModelAgentConfig{
		Name:        "weather",
		Description: "Weather",
		Model:       stand,
		ToolsConfig: adk.ToolsConfig{
			ToolsNodeConfig: compose.ToolsNodeConfig{Tools: []tool.BaseTool{t}},
		},
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(label)
	iter := adk.NewRunner(ctx, adk.RunnerConfig{Agent: agent}).Query(ctx, "weather in Atlantis?")
	for {
		event, ok := iter.Next()
		if !ok {
			break
		}
		if event.Err != nil {
			fmt.Println("  error:", event.Err)
			break
		}
		msg := event.Output.MessageOutput.Message
		fmt.Printf("  %s: %s %s\n", msg.Role, msg.Content, callNames(msg))
	}
}

func callNames(m *schema.Message) string {
	if len(m.ToolCalls) == 0 {
		return ""
	}
	return "(calls " + m.ToolCalls[0].Function.Name + ")"
}

func main() {
	ctx := context.Background()

	t, err := utils.InferTool("weather", "Weather for a city", lookup)
	if err != nil {
		panic(err)
	}
	run(ctx, "as it comes:", t)

	// Turn the tool's error into text the model can read.
	soft := utils.WrapInvokableToolWithErrorHandler(t, func(ctx context.Context, err error) string {
		return "tool failed: " + err.Error()
	})
	run(ctx, "with an error handler:", soft)
}
