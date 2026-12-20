package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"

	"google.golang.org/adk/v2/agent"
	"google.golang.org/adk/v2/agent/llmagent"
	"google.golang.org/adk/v2/model"
	"google.golang.org/adk/v2/runner"
	"google.golang.org/adk/v2/tool"
	"google.golang.org/adk/v2/tool/functiontool"
	"google.golang.org/genai"

	"example.com/adkdemo/standin"
)

type trackArgs struct {
	ID string `json:"id" jsonschema:"the parcel number, like PK-1042"`
}

type trackResult struct {
	Status string `json:"status"`
	Depot  string `json:"depot"`
}

func track(ctx agent.Context, args trackArgs) (trackResult, error) {
	if args.ID == "PK-1042" {
		return trackResult{Status: "out for delivery", Depot: "Leeds"}, nil
	}
	return trackResult{}, fmt.Errorf("no parcel %q", args.ID)
}

func main() {
	ctx := context.Background()

	// The stand-in model: if the last message is a tool result, it reads the
	// result out. Otherwise it asks for the tool, using the parcel number it
	// finds in the question.
	var sent *model.LLMRequest // the first request the model gets, kept to print later
	llm := &standin.Model{Reply: func(req *model.LLMRequest) *genai.Content {
		if sent == nil {
			sent = req
		}
		if res, ok := standin.ToolResult(req); ok {
			return standin.Say(fmt.Sprintf("It's %v, at the %v depot.", res["status"], res["depot"]))
		}
		words := strings.Fields(standin.LastText(req))
		return standin.Call("track_parcel", map[string]any{"id": words[len(words)-1]})
	}}

	trackTool, err := functiontool.New(functiontool.Config{
		Name:        "track_parcel",
		Description: "Looks up where a parcel is.",
	}, track)
	if err != nil {
		log.Fatal(err)
	}

	parcels, err := llmagent.New(llmagent.Config{
		Name:        "parcels",
		Model:       llm,
		Instruction: "You answer questions about parcels. Use the tool; don't guess.",
		Tools:       []tool.Tool{trackTool},
	})
	if err != nil {
		log.Fatal(err)
	}

	r, err := runner.NewInMemory("parcel-app", parcels)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("== the events that come back ==")
	question := genai.NewContentFromText("Where is parcel PK-1042", genai.RoleUser)
	for ev, err := range r.Run(ctx, "sam", "chat-1", question, agent.RunConfig{}) {
		if err != nil {
			log.Fatal(err)
		}
		for _, p := range ev.Content.Parts {
			switch {
			case p.FunctionCall != nil:
				fmt.Printf("%-8s calls %s(%v)\n", ev.Author, p.FunctionCall.Name, p.FunctionCall.Args)
			case p.FunctionResponse != nil:
				fmt.Printf("%-8s got   %v\n", ev.Author, p.FunctionResponse.Response)
			default:
				fmt.Printf("%-8s says  %q (final: %v)\n", ev.Author, p.Text, ev.IsFinalResponse())
			}
		}
	}
	fmt.Println("model calls:", llm.Calls())

	fmt.Println("\n== what the agent sent the model the first time ==")
	fmt.Println("instruction:", sent.Config.SystemInstruction.Parts[0].Text)
	decl, _ := json.MarshalIndent(sent.Config.Tools[0].FunctionDeclarations[0], "", "  ")
	fmt.Println("tool:", string(decl))
}
