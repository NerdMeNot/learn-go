package main

import (
	"context"
	"fmt"
	"time"

	"github.com/open-feature/go-sdk/openfeature"
	"github.com/open-feature/go-sdk/openfeature/memprovider"
)

// slow stands in for a provider that has to reach a server before it is ready.
// It is the in-memory provider with a 300 millisecond Init; no real server is involved.
type slow struct{ *memprovider.InMemoryProvider }

func (slow) Init(openfeature.EvaluationContext) error {
	time.Sleep(300 * time.Millisecond)
	return nil
}

func (slow) Shutdown() {}

func newSlow() slow {
	return slow{memprovider.NewInMemoryProvider(map[string]memprovider.InMemoryFlag{
		"new-checkout": {
			Key: "new-checkout", State: memprovider.Enabled, DefaultVariant: "on",
			Variants: map[string]any{"on": true},
		},
	})}
}

func main() {
	ctx := context.Background()
	client := openfeature.NewDefaultClient()

	ask := func(when string) {
		d, err := client.BooleanValueDetails(ctx, "new-checkout", false, openfeature.EvaluationContext{})
		fmt.Printf("%-28s state=%-9s got=%-5v reason=%s code=%q (err is nil: %v)\n",
			when, client.State(), d.Value, d.Reason, d.ErrorCode, err == nil)
	}

	openfeature.SetProvider(newSlow())
	ask("right after SetProvider:")
	for client.State() != openfeature.ReadyState {
		time.Sleep(10 * time.Millisecond)
	}
	ask("once it reports ready:")

	openfeature.SetProviderAndWait(newSlow())
	ask("right after ...AndWait:")
}
