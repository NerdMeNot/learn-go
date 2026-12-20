package main

import (
	"context"
	"fmt"

	"github.com/open-feature/go-sdk/openfeature"
	"github.com/open-feature/go-sdk/openfeature/memprovider"
)

// echo is a flag whose value is whatever the provider was told about region and plan.
func echo(this memprovider.InMemoryFlag, flat openfeature.FlattenedContext) (any, openfeature.ProviderResolutionDetail) {
	return fmt.Sprintf("region=%v plan=%v", flat["region"], flat["plan"]),
		openfeature.ProviderResolutionDetail{Reason: openfeature.TargetingMatchReason}
}

func main() {
	ctx := context.Background()
	fn := echo
	evaluator := memprovider.ContextEvaluator(&fn)
	err := openfeature.SetProviderAndWait(memprovider.NewInMemoryProvider(map[string]memprovider.InMemoryFlag{
		"echo": {Key: "echo", State: memprovider.Enabled, DefaultVariant: "x",
			Variants: map[string]any{"x": ""}, ContextEvaluator: evaluator},
	}))
	if err != nil {
		panic(err)
	}

	// Global: every evaluation in the process.
	openfeature.SetEvaluationContext(openfeature.NewTargetlessEvaluationContext(
		map[string]any{"region": "global-region", "plan": "global-plan"}))

	// Client: every evaluation made through this client.
	client := openfeature.NewDefaultClient()
	client.SetEvaluationContext(openfeature.NewTargetlessEvaluationContext(
		map[string]any{"region": "client-region"}))

	fmt.Println("global + client:   ", client.String(ctx, "echo", "", openfeature.EvaluationContext{}))

	// Transaction: travels inside the context.Context, for example one request.
	reqCtx := openfeature.WithTransactionContext(ctx, openfeature.NewTargetlessEvaluationContext(
		map[string]any{"region": "request-region"}))
	fmt.Println("+ transaction:     ", client.String(reqCtx, "echo", "", openfeature.EvaluationContext{}))

	// Invocation: passed to this one call.
	call := openfeature.NewTargetlessEvaluationContext(map[string]any{"region": "call-region"})
	fmt.Println("+ this call:       ", client.String(reqCtx, "echo", "", call))
}
