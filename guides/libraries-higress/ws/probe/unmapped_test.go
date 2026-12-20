package main

import (
	"testing"

	"github.com/higress-group/wasm-go/pkg/test"
)

func TestUnmapped(t *testing.T) {
	test.RunTest(t, func(t *testing.T) {
		for _, model := range []string{"gpt-4o", "gpt-4o-mini"} {
			body := `{"model":"` + model + `","messages":[{"role":"user","content":"hi"}]}`
			got := send(t, configs["claude"], "/v1/chat/completions", body)
			say(t, "caller asks for %-12s Claude is sent %v", model, field(got.body, "model"))
		}
	})
}
