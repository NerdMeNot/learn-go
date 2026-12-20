package main

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/cloudwego/eino/adk"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/components/tool/utils"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"

	"example.com/eino/fake"
)

type WeatherArgs struct {
	City string `json:"city" jsonschema:"description=Name of the city"`
}

type Weather struct {
	TempC int    `json:"temp_c"`
	Sky   string `json:"sky"`
}

func main() {
	ctx := context.Background()

	weather, err := utils.InferTool("get_weather", "Current weather for a city",
		func(ctx context.Context, in WeatherArgs) (Weather, error) {
			return Weather{TempC: 4, Sky: "snow"}, nil
		})
	if err != nil {
		panic(err)
	}

	// The stand-in model: ask for the tool once, then answer from what it said.
	stand := &fake.Model{Script: func(history []*schema.Message, tools []*schema.ToolInfo) *schema.Message {
		last := fake.Last(history)
		if last.Role == schema.Tool {
			var w Weather
			if err := json.Unmarshal([]byte(last.Content), &w); err != nil {
				return schema.AssistantMessage("I could not read the tool's answer.", nil)
			}
			return schema.AssistantMessage(fmt.Sprintf("It is %d degrees with %s in Oslo.", w.TempC, w.Sky), nil)
		}
		for _, t := range tools {
			js, err := t.ParamsOneOf.ToJSONSchema()
			if err != nil {
				panic(err)
			}
			args, _ := json.Marshal(js)
			fmt.Printf("model was offered: %s (%s) %s\n", t.Name, t.Desc, args)
		}
		return fake.Call("call_1", "get_weather", `{"city":"Oslo"}`)
	}}

	agent, err := adk.NewChatModelAgent(ctx, &adk.ChatModelAgentConfig{
		Name:        "weather",
		Description: "Answers weather questions",
		Instruction: "You answer weather questions.",
		Model:       stand,
		ToolsConfig: adk.ToolsConfig{
			ToolsNodeConfig: compose.ToolsNodeConfig{Tools: []tool.BaseTool{weather}},
		},
	})
	if err != nil {
		panic(err)
	}

	runner := adk.NewRunner(ctx, adk.RunnerConfig{Agent: agent})
	iter := runner.Query(ctx, "What's the weather in Oslo?")
	for {
		event, ok := iter.Next()
		if !ok {
			break
		}
		if event.Err != nil {
			fmt.Println("error:", event.Err)
			break
		}
		msg := event.Output.MessageOutput.Message
		switch {
		case len(msg.ToolCalls) > 0:
			fmt.Printf("%s asks for %s(%s)\n", msg.Role, msg.ToolCalls[0].Function.Name, msg.ToolCalls[0].Function.Arguments)
		default:
			fmt.Printf("%s says %s\n", msg.Role, msg.Content)
		}
	}
}
