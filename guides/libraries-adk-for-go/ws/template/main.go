package main

import (
	"context"
	"fmt"
	"log"

	"google.golang.org/adk/v2/agent"
	"google.golang.org/adk/v2/agent/llmagent"
	"google.golang.org/adk/v2/model"
	"google.golang.org/adk/v2/runner"
	"google.golang.org/genai"

	"example.com/adkdemo/standin"
)

func main() {
	ctx := context.Background()

	cases := []struct {
		instruction string
		state       map[string]any
	}{
		{instruction: `Answer in the form {status}: {detail}.`},
		{instruction: `Answer in the form {status?}: {detail?}.`},
		{instruction: `Answer as JSON, like {"status": "ok"}.`},
		{instruction: `Greet the customer as {name}.`, state: map[string]any{"name": "Sam"}},
	}

	for _, c := range cases {
		var instruction string
		llm := &standin.Model{Reply: func(req *model.LLMRequest) *genai.Content {
			instruction = req.Config.SystemInstruction.Parts[0].Text
			return standin.Say("ok")
		}}
		a, err := llmagent.New(llmagent.Config{Name: "replier", Model: llm, Instruction: c.instruction})
		if err != nil {
			log.Fatal(err)
		}
		r, err := runner.NewInMemory("template-app", a)
		if err != nil {
			log.Fatal(err)
		}

		fmt.Println("instruction:", c.instruction)
		msg := genai.NewContentFromText("hi", genai.RoleUser)
		var runErr error
		for _, err := range r.Run(ctx, "sam", "chat-1", msg, agent.RunConfig{}, runner.WithStateDelta(c.state)) {
			if err != nil {
				runErr = err
				break
			}
		}
		if runErr != nil {
			fmt.Println("  the run failed:", runErr)
			continue
		}
		fmt.Printf("  the model was sent: %q\n", firstLine(instruction))
	}
}

func firstLine(s string) string {
	for i, c := range s {
		if c == '\n' {
			return s[:i]
		}
	}
	return s
}
