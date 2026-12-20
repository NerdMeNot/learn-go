package main

import (
	"context"
	"fmt"

	"github.com/open-feature/go-sdk/openfeature"
	"github.com/open-feature/go-sdk/openfeature/memprovider"
)

func main() {
	ctx := context.Background()

	err := openfeature.SetProviderAndWait(memprovider.NewInMemoryProvider(map[string]memprovider.InMemoryFlag{
		"dark-mode": {
			Key: "dark-mode", State: memprovider.Enabled, DefaultVariant: "on",
			Variants: map[string]any{"on": true},
		},
		"page-size": {
			Key: "page-size", State: memprovider.Enabled, DefaultVariant: "normal",
			Variants: map[string]any{"normal": 25},
		},
		"old-search": {
			Key: "old-search", State: memprovider.Disabled, DefaultVariant: "on",
			Variants: map[string]any{"on": true},
		},
	}))
	if err != nil {
		panic(err)
	}
	client := openfeature.NewDefaultClient()
	none := openfeature.EvaluationContext{}

	// check asks for a boolean two ways: the short way, and the way that says why.
	check := func(what, key string, fallback bool) {
		got := client.Boolean(ctx, key, fallback, none)
		d, err := client.BooleanValueDetails(ctx, key, fallback, none)
		fmt.Printf("%s\n  Boolean(%q, %v) = %v\n  reason=%s code=%q err=%v\n\n",
			what, key, fallback, got, d.Reason, d.ErrorCode, err)
	}

	check("a flag that exists:", "dark-mode", false)
	check("a typo in the flag name:", "dark-mod", false)
	check("a number asked for as a boolean:", "page-size", false)
	check("a flag someone switched off, with true as the fallback:", "old-search", true)
}
