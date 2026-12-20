package main

import (
	"strings"
	"testing"

	"github.com/higress-group/wasm-go/pkg/test"
)

func TestLeftovers(t *testing.T) {
	test.RunTest(t, func(t *testing.T) {
		say(t, "the caller's own credential is %q", callerKey)
		for _, name := range []string{"openai", "claude", "qwen"} {
			got := send(t, configs[name], "/v1/chat/completions", question)
			for _, h := range got.headers {
				if strings.Contains(h[1], callerKey) {
					say(t, "  %s request still carries it in %s", name, h[0])
				}
			}
		}
	})
}
