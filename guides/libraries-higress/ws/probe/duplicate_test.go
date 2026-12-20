package main

import (
	"testing"

	"github.com/higress-group/wasm-go/pkg/test"
)

func TestDuplicate(t *testing.T) {
	test.RunTest(t, func(t *testing.T) {
		twice := `{"model":"gpt-4o","model":"something-else","messages":[{"role":"user","content":"hi"}]}`
		got := send(t, configs["claude"], "/v1/chat/completions", twice)
		say(t, "a body that names the model twice: the plugin answers by itself with %s", got.local)
	})
}
