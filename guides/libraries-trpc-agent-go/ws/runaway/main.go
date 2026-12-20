package main

import (
	"context"
	"fmt"

	"example.com/agents/fakeai"
	"trpc.group/trpc-go/trpc-agent-go/agent/llmagent"
	"trpc.group/trpc-go/trpc-agent-go/model"
	"trpc.group/trpc-go/trpc-agent-go/model/openai"
	"trpc.group/trpc-go/trpc-agent-go/runner"
	"trpc.group/trpc-go/trpc-agent-go/tool"
	"trpc.group/trpc-go/trpc-agent-go/tool/function"
)

type lookupReq struct {
	Query string `json:"query" jsonschema:"description=What to look up,required"`
}

type lookupRsp struct {
	Answer string `json:"answer"`
}

func lookup(ctx context.Context, r lookupReq) (lookupRsp, error) {
	return lookupRsp{Answer: "no luck, try again"}, nil
}

// run asks a model that never stops asking for the tool. After 25 calls to
// the model we cancel the context ourselves, so this program ends.
func run(label string, opts ...llmagent.Option) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	calls := 0
	srv := fakeai.Start(func(n int, req fakeai.Request) fakeai.Reply {
		calls = n
		if n == 25 {
			cancel()
		}
		return fakeai.Reply{ToolName: "lookup", ToolArgs: `{"query":"the meaning of life"}`}
	})
	defer srv.Close()

	m := openai.New("fake-model", openai.WithBaseURL(srv.URL), openai.WithAPIKey("not-a-real-key"))
	lookupTool := function.NewFunctionTool(lookup,
		function.WithName("lookup"),
		function.WithDescription("Look something up."))
	opts = append(opts, llmagent.WithModel(m), llmagent.WithTools([]tool.Tool{lookupTool}))
	r := runner.NewRunner("demo", llmagent.New("assistant", opts...))

	fmt.Println(label)
	events, err := r.Run(ctx, "user-1", "session-1", model.NewUserMessage("Look it up."))
	if err != nil {
		panic(err)
	}
	for e := range events {
		if e.Error != nil {
			fmt.Printf("  event %s: %s\n", e.Object, e.Error.Message)
		}
	}
	fmt.Printf("  the model was called %d times\n", calls)
}

func main() {
	run("no limit set")
	run("WithMaxToolIterations(3)", llmagent.WithMaxToolIterations(3))
}
