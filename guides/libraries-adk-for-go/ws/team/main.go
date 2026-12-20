package main

import (
	"context"
	"fmt"
	"log"
	"strings"

	"google.golang.org/adk/v2/agent"
	"google.golang.org/adk/v2/agent/llmagent"
	"google.golang.org/adk/v2/model"
	"google.golang.org/adk/v2/runner"
	"google.golang.org/genai"

	"example.com/adkdemo/standin"
)

func main() {
	ctx := context.Background()

	billing, err := llmagent.New(llmagent.Config{
		Name:        "billing",
		Description: "Handles refunds and invoices.",
		Model: &standin.Model{Reply: func(req *model.LLMRequest) *genai.Content {
			return standin.Say("Billing here. I've started that refund.")
		}},
	})
	if err != nil {
		log.Fatal(err)
	}

	shipping, err := llmagent.New(llmagent.Config{
		Name:        "shipping",
		Description: "Tracks parcels and reroutes deliveries.",
		Model: &standin.Model{Reply: func(req *model.LLMRequest) *genai.Content {
			return standin.Say("Shipping here. It's on the van.")
		}},
	})
	if err != nil {
		log.Fatal(err)
	}

	// The front desk decides who gets the question. Its stand-in model picks a
	// team by looking for a word in the message.
	var toolsSeen []string
	frontDesk, err := llmagent.New(llmagent.Config{
		Name:        "front_desk",
		Description: "Sends each question to the right team.",
		Instruction: "Pass the customer to the right team.",
		SubAgents:   []agent.Agent{billing, shipping},
		Model: &standin.Model{Reply: func(req *model.LLMRequest) *genai.Content {
			for _, d := range req.Config.Tools[0].FunctionDeclarations {
				toolsSeen = append(toolsSeen, d.Name)
			}
			team := "shipping"
			if strings.Contains(standin.LastText(req), "refund") {
				team = "billing"
			}
			return standin.Call("transfer_to_agent", map[string]any{"agent_name": team})
		}},
	})
	if err != nil {
		log.Fatal(err)
	}

	r, err := runner.NewInMemory("support", frontDesk)
	if err != nil {
		log.Fatal(err)
	}

	for _, question := range []string{"I'd like a refund", "Thanks. Anything else I should know?"} {
		fmt.Printf("\nuser: %s\n", question)
		msg := genai.NewContentFromText(question, genai.RoleUser)
		for ev, err := range r.Run(ctx, "sam", "chat-1", msg, agent.RunConfig{}) {
			if err != nil {
				log.Fatal(err)
			}
			for _, p := range ev.Content.Parts {
				switch {
				case p.FunctionCall != nil:
					fmt.Printf("  %-10s calls %s(%v)\n", ev.Author, p.FunctionCall.Name, p.FunctionCall.Args)
				case p.FunctionResponse != nil:
					fmt.Printf("  %-10s got   %v\n", ev.Author, p.FunctionResponse.Response)
				default:
					fmt.Printf("  %-10s says  %q\n", ev.Author, p.Text)
				}
			}
		}
	}
	fmt.Println("\ntools the front desk was offered:", toolsSeen)
}
