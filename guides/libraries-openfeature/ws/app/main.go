package main

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/open-feature/go-sdk/openfeature"
	"github.com/open-feature/go-sdk/openfeature/memprovider"
)

// staffOnly turns the flag on for people with a shop email address.
func staffOnly(this memprovider.InMemoryFlag, flat openfeature.FlattenedContext) (any, openfeature.ProviderResolutionDetail) {
	email, _ := flat["email"].(string)
	if strings.HasSuffix(email, "@shop.example") {
		return this.Variants["on"], openfeature.ProviderResolutionDetail{
			Variant: "on",
			Reason:  openfeature.TargetingMatchReason,
		}
	}
	return this.Variants[this.DefaultVariant], openfeature.ProviderResolutionDetail{
		Variant: this.DefaultVariant,
		Reason:  openfeature.DefaultReason,
	}
}

func main() {
	ctx := context.Background()

	// The provider wants a pointer to a function, and you can't take the address of a declared one.
	fn := staffOnly
	evaluator := memprovider.ContextEvaluator(&fn)
	provider := memprovider.NewInMemoryProvider(map[string]memprovider.InMemoryFlag{
		"new-checkout": {
			Key:              "new-checkout",
			State:            memprovider.Enabled,
			DefaultVariant:   "off",
			Variants:         map[string]any{"on": true, "off": false},
			ContextEvaluator: evaluator,
		},
		"max-basket": {
			Key:            "max-basket",
			State:          memprovider.Enabled,
			DefaultVariant: "normal",
			Variants:       map[string]any{"normal": 20},
		},
	})
	if err := openfeature.SetProviderAndWait(provider); err != nil {
		log.Fatal(err)
	}
	client := openfeature.NewDefaultClient()

	show := func(label string) {
		fmt.Println(label)
		for _, email := range []string{"sam@shop.example", "pat@gmail.example"} {
			who := openfeature.NewEvaluationContext(email, map[string]any{"email": email})
			d, err := client.BooleanValueDetails(ctx, "new-checkout", false, who)
			if err != nil {
				log.Fatal(err)
			}
			fmt.Printf("  %-18s new-checkout=%-5v reason=%s\n", email, d.Value, d.Reason)
		}
	}

	show("flag is staff only:")

	limit := client.Int(ctx, "max-basket", 10, openfeature.EvaluationContext{})
	fmt.Println("max-basket:", limit)

	// Same code, new flag settings: no restart, no new build.
	provider.UpdateFlags(map[string]memprovider.InMemoryFlag{
		"new-checkout": {
			Key:            "new-checkout",
			State:          memprovider.Enabled,
			DefaultVariant: "on",
			Variants:       map[string]any{"on": true, "off": false},
		},
	})
	show("after UpdateFlags turns it on for everyone:")
}
