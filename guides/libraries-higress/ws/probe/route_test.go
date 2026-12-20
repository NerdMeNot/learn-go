package main

import (
	"testing"

	"github.com/higress-group/wasm-go/pkg/test"
)

// The same OpenAI-style question, sent to the plugin once per provider.
const question = `{"model":"gpt-4o","messages":[` +
	`{"role":"system","content":"Answer in one word."},` +
	`{"role":"user","content":"What is the capital of Australia?"}]}`

func TestRoute(t *testing.T) {
	test.RunTest(t, func(t *testing.T) {
		for _, name := range []string{"openai", "claude", "qwen"} {
			got := send(t, configs[name], "/v1/chat/completions", question)
			say(t, "== %s", name)
			for _, h := range got.headers {
				say(t, "  %s: %s", h[0], h[1])
			}
			say(t, "  body: %s", got.body)
		}
	})
}
