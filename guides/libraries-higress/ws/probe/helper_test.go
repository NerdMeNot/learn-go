package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"sort"
	"strings"
	"testing"

	"github.com/higress-group/proxy-wasm-go-sdk/proxywasm/types"
	"github.com/higress-group/wasm-go/pkg/test"
	"github.com/stretchr/testify/require"
)

// The test host logs every call the plugin makes. Silence it so only our lines show.
func init() { log.SetOutput(io.Discard) }

// The caller's own credential. The plugin is supposed to swap it for the provider's token.
const callerKey = "Bearer caller-key-123"

// Plugin configs, one per provider. The tokens are made up: nothing here talks to a real service.
var configs = map[string]string{
	"openai": `{"provider":{"type":"openai","apiTokens":["demo-token-openai"]}}`,
	"claude": `{"provider":{"type":"claude","apiTokens":["demo-token-claude"],` +
		`"modelMapping":{"gpt-4o":"claude-haiku-5-5"}}}`,
	"qwen": `{"provider":{"type":"qwen","apiTokens":["demo-token-qwen"],` +
		`"modelMapping":{"gpt-4o":"qwen-turbo"}}}`,
}

// say prints once per test, from the WebAssembly run, so the output is not doubled.
func say(t *testing.T, format string, args ...any) {
	if strings.HasSuffix(t.Name(), "/wasm") {
		fmt.Printf(format+"\n", args...)
	}
}

// sent is what the plugin leaves on the request before Envoy forwards it.
type sent struct {
	headers [][2]string
	body    []byte
	local   string // set when the plugin answered by itself instead of forwarding
}

// send starts the plugin with config and pushes one POST request through it.
func send(t *testing.T, config, path, body string) sent {
	host, status := test.NewTestHost(json.RawMessage(config))
	defer host.Reset()
	require.Equal(t, types.OnPluginStartStatusOK, status)

	host.CallOnHttpRequestHeaders([][2]string{
		{":authority", "gateway.example.com"},
		{":path", path},
		{":method", "POST"},
		{"content-type", "application/json"},
		{"authorization", callerKey},
	})
	host.CallOnHttpRequestBody([]byte(body))

	out := sent{headers: host.GetRequestHeaders(), body: host.GetRequestBody()}
	if local := host.GetLocalResponse(); local != nil {
		out.local = fmt.Sprintf("%d %s", local.StatusCode, local.Data)
	}
	sort.Slice(out.headers, func(i, j int) bool { return out.headers[i][0] < out.headers[j][0] })
	return out
}

// reply pushes one request through the plugin, then hands it a pretend answer from the
// provider, and returns what the caller would be sent back. The answer is made up by us.
func reply(t *testing.T, config, upstream string) string {
	host, status := test.NewTestHost(json.RawMessage(config))
	defer host.Reset()
	require.Equal(t, types.OnPluginStartStatusOK, status)

	host.CallOnHttpRequestHeaders([][2]string{
		{":authority", "gateway.example.com"},
		{":path", "/v1/chat/completions"},
		{":method", "POST"},
		{"content-type", "application/json"},
	})
	host.CallOnHttpRequestBody([]byte(question))

	// Without this, the plugin thinks the gateway answered by itself and leaves the body alone.
	require.NoError(t, host.SetProperty([]string{"response", "code_details"}, []byte("via_upstream")))
	host.CallOnHttpResponseHeaders([][2]string{{":status", "200"}, {"content-type", "application/json"}})
	host.CallOnHttpResponseBody([]byte(upstream))
	return string(host.GetResponseBody())
}

// field reads one top-level field from a JSON body.
func field(body []byte, name string) any {
	var m map[string]any
	if err := json.Unmarshal(body, &m); err != nil {
		return err
	}
	return m[name]
}
