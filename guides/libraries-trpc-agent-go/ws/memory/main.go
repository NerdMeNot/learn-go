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
)

func main() {
	srv := fakeai.Start(func(n int, req fakeai.Request) fakeai.Reply {
		var seen []string
		for _, m := range req.Messages {
			seen = append(seen, m.Role+": "+m.Content)
		}
		fmt.Printf("  the model was sent %d messages: %s\n", len(req.Messages), strings.Join(seen, " | "))
		return fakeai.Reply{Text: fmt.Sprintf("answer %d", n)}
	})
	defer srv.Close()

	m := openai.New("fake-model", openai.WithBaseURL(srv.URL), openai.WithAPIKey("not-a-real-key"))
	newRunner := func() runner.Runner {
		return runner.NewRunner("demo", llmagent.New("assistant",
			llmagent.WithModel(m),
			llmagent.WithInstruction("Be brief.")))
	}
	ask := func(r runner.Runner, user, session, text string) {
		fmt.Printf("%s / %s: %q\n", user, session, text)
		events, err := r.Run(context.Background(), user, session, model.NewUserMessage(text))
		if err != nil {
			panic(err)
		}
		for range events {
		}
	}

	r := newRunner()
	ask(r, "ada", "chat-1", "My name is Ada.")
	ask(r, "ada", "chat-1", "What is my name?")
	ask(r, "ada", "chat-2", "What is my name?")
	ask(r, "bob", "chat-1", "What is my name?")
	fmt.Println("-- a new runner, as after a restart --")
	ask(newRunner(), "ada", "chat-1", "What is my name?")
}
