// Package fakeai is a stand-in for a model provider. It answers the
// OpenAI chat completions request that tRPC-Agent-Go's openai model sends,
// with whatever the script function says. No real model is involved.
package fakeai

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync/atomic"
)

// Message is one message of the conversation the agent sent.
type Message struct {
	Role       string `json:"role"`
	Content    string `json:"content"`
	ToolCallID string `json:"tool_call_id"`
}

// Request is the part of the request the scripts look at.
type Request struct {
	Messages []Message         `json:"messages"`
	Tools    []json.RawMessage `json:"tools"`
	Raw      []byte            `json:"-"`
}

// Reply is what the fake model says: text, or a call to one tool.
type Reply struct {
	Text     string
	ToolName string
	ToolArgs string
	Status   int // a non-zero status turns the reply into an HTTP error
}

// Start runs the fake provider. Close the server when done.
func Start(script func(n int, req Request) Reply) *httptest.Server {
	var calls atomic.Int64
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var req Request
		json.Unmarshal(raw, &req)
		req.Raw = raw
		n := int(calls.Add(1))
		reply := script(n, req)
		if reply.Status != 0 {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(reply.Status)
			io.WriteString(w, `{"error":{"message":"the fake provider is having a bad day","type":"server_error"}}`)
			return
		}
		msg := map[string]any{"role": "assistant", "content": reply.Text}
		reason := "stop"
		if reply.ToolName != "" {
			reason = "tool_calls"
			msg["content"] = nil
			msg["tool_calls"] = []map[string]any{{
				"id":   "call_" + strconv.Itoa(n),
				"type": "function",
				"function": map[string]any{
					"name":      reply.ToolName,
					"arguments": reply.ToolArgs,
				},
			}}
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"id":      "chatcmpl-" + strconv.Itoa(n),
			"object":  "chat.completion",
			"created": 1,
			"model":   "fake-model",
			"choices": []map[string]any{{"index": 0, "message": msg, "finish_reason": reason}},
			"usage":   map[string]int{"prompt_tokens": 10, "completion_tokens": 5, "total_tokens": 15},
		})
	}))
}
