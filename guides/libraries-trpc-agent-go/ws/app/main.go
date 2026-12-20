package main

import (
	"context"
	"fmt"
	"strings"

	"example.com/agents/fakeai"
	"trpc.group/trpc-go/trpc-agent-go/agent/llmagent"
	"trpc.group/trpc-go/trpc-agent-go/model"
	"trpc.group/trpc-go/trpc-agent-go/model/openai"
	"trpc.group/trpc-go/trpc-agent-go/runner"
	"trpc.group/trpc-go/trpc-agent-go/tool"
	"trpc.group/trpc-go/trpc-agent-go/tool/function"
)

type calcReq struct {
	A  float64 `json:"a" jsonschema:"description=First number,required"`
	B  float64 `json:"b" jsonschema:"description=Second number,required"`
	Op string  `json:"op" jsonschema:"description=The operation,enum=add,enum=mul,required"`
}

type calcRsp struct {
	Result float64 `json:"result"`
}

func calc(ctx context.Context, r calcReq) (calcRsp, error) {
	if r.Op == "mul" {
		return calcRsp{r.A * r.B}, nil
	}
	return calcRsp{r.A + r.B}, nil
}

func main() {
	// A stand-in for the model provider: first it asks for the calculator,
	// then it turns the tool's answer into a sentence.
	srv := fakeai.Start(func(n int, req fakeai.Request) fakeai.Reply {
		if n == 1 {
			fmt.Printf("what the model was sent: %d messages, tools: %s\n\n", len(req.Messages), req.Tools[0])
			return fakeai.Reply{ToolName: "calculator", ToolArgs: `{"a":2,"b":3,"op":"add"}`}
		}
		last := req.Messages[len(req.Messages)-1]
		return fakeai.Reply{Text: "The answer is " + last.Content}
	})
	defer srv.Close()

	m := openai.New("fake-model", openai.WithBaseURL(srv.URL), openai.WithAPIKey("not-a-real-key"))
	calculator := function.NewFunctionTool(calc,
		function.WithName("calculator"),
		function.WithDescription("Add or multiply two numbers."))
	agent := llmagent.New("assistant",
		llmagent.WithModel(m),
		llmagent.WithTools([]tool.Tool{calculator}))
	r := runner.NewRunner("demo", agent)

	events, err := r.Run(context.Background(), "user-1", "session-1", model.NewUserMessage("What is 2 + 3?"))
	if err != nil {
		panic(err)
	}
	for e := range events {
		var what []string
		for _, c := range e.Response.Choices {
			if c.Message.Content != "" {
				what = append(what, fmt.Sprintf("says %q", c.Message.Content))
			}
			for _, tc := range c.Message.ToolCalls {
				what = append(what, fmt.Sprintf("calls %s(%s)", tc.Function.Name, tc.Function.Arguments))
			}
		}
		fmt.Printf("%-24s %s\n", e.Object, strings.Join(what, ", "))
	}
}
