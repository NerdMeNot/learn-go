package main

import (
	"testing"

	"github.com/higress-group/wasm-go/pkg/test"
)

func TestOddPath(t *testing.T) {
	test.RunTest(t, func(t *testing.T) {
		for _, path := range []string{"/v1/chat/completions", "/v1/chat/completions/"} {
			got := send(t, configs["claude"], path, question)
			var host, route, key string
			for _, h := range got.headers {
				switch h[0] {
				case ":authority":
					host = h[1]
				case ":path":
					route = h[1]
				case "x-api-key":
					key = h[1]
				}
			}
			say(t, "caller asks for %s", path)
			say(t, "  forwarded to %s%s with x-api-key %s", host, route, key)
			say(t, "  body: %s", got.body)
		}
	})
}
