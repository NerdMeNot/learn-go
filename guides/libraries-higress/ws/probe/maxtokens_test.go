package main

import (
	"testing"

	"github.com/higress-group/wasm-go/pkg/test"
)

func TestMaxTokens(t *testing.T) {
	test.RunTest(t, func(t *testing.T) {
		silent := send(t, configs["claude"], "/v1/chat/completions", question)
		say(t, "caller sends no max_tokens: Claude is sent %v", field(silent.body, "max_tokens"))

		asked := `{"model":"gpt-4o","max_tokens":100,"messages":[{"role":"user","content":"hi"}]}`
		loud := send(t, configs["claude"], "/v1/chat/completions", asked)
		say(t, "caller sends max_tokens 100: Claude is sent %v", field(loud.body, "max_tokens"))

		// A pretend answer that ran into the limit.
		cutOff := `{"id":"msg_1","type":"message","role":"assistant","model":"claude-haiku-5-5",` +
			`"content":[{"type":"text","text":"Canberr"}],"stop_reason":"max_tokens",` +
			`"usage":{"input_tokens":20,"output_tokens":4096}}`
		say(t, "")
		say(t, "the caller gets back:")
		say(t, "%s", reply(t, configs["claude"], cutOff))
	})
}
