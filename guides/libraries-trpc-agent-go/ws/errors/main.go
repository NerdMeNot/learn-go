package main

import (
	"context"
	"errors"
	"fmt"

	"example.com/agents/fakeai"
	"trpc.group/trpc-go/trpc-agent-go/agent/llmagent"
	"trpc.group/trpc-go/trpc-agent-go/model"
	"trpc.group/trpc-go/trpc-agent-go/model/openai"
	"trpc.group/trpc-go/trpc-agent-go/runner"
	"trpc.group/trpc-go/trpc-agent-go/tool"
	"trpc.group/trpc-go/trpc-agent-go/tool/function"
)

type weatherReq struct {
	City string `json:"city" jsonschema:"description=The city,required"`
}

type weatherRsp struct {
	Forecast string `json:"forecast"`
}

func weather(ctx context.Context, r weatherReq) (weatherRsp, error) {
	return weatherRsp{}, errors.New("weather service is down")
}

// ask runs one question against a fake provider and prints what comes back.
func ask(label string, script func(n int, req fakeai.Request) fakeai.Reply) {
	srv := fakeai.Start(script)
	defer srv.Close()

	m := openai.New("fake-model", openai.WithBaseURL(srv.URL), openai.WithAPIKey("not-a-real-key"))
	weatherTool := function.NewFunctionTool(weather,
		function.WithName("weather"),
		function.WithDescription("Get the forecast for a city."))
	r := runner.NewRunner("demo", llmagent.New("assistant",
		llmagent.WithModel(m),
		llmagent.WithTools([]tool.Tool{weatherTool})))

	events, err := r.Run(context.Background(), "user-1", "session-1", model.NewUserMessage("Weather in Oslo?"))
	fmt.Printf("== %s\nRun returned err = %v\n", label, err)
	streamed, final := "", ""
	for e := range events {
		// The loop from the README, which prints the text of streamed chunks.
		if e.Object == "chat.completion.chunk" {
			streamed += e.Response.Choices[0].Delta.Content
		}
		if e.Error != nil {
			fmt.Printf("an event carries an error: %s (%s)\n", e.Error.Message, e.Error.Type)
		}
		if e.IsFinalResponse() && len(e.Choices) > 0 {
			final = e.Choices[0].Message.Content
		}
	}
	fmt.Printf("README loop printed: %q\nfinal response text: %q\n\n", streamed, final)
}

func main() {
	ask("the provider is down", func(n int, req fakeai.Request) fakeai.Reply {
		return fakeai.Reply{Status: 500}
	})
	ask("a tool returns an error", func(n int, req fakeai.Request) fakeai.Reply {
		if n == 1 {
			return fakeai.Reply{ToolName: "weather", ToolArgs: `{"city":"Oslo"}`}
		}
		last := req.Messages[len(req.Messages)-1]
		return fakeai.Reply{Text: "The tool told me: " + last.Content}
	})
}
