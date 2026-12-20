// Package standin is a stand-in for a language model. It calls no service and
// has no intelligence: it runs a function you give it, and that function
// decides what the "model" says next.
package standin

import (
	"context"
	"iter"
	"sync/atomic"

	"google.golang.org/adk/v2/model"
	"google.golang.org/genai"
)

// Model implements model.LLM.
type Model struct {
	Reply func(req *model.LLMRequest) *genai.Content
	calls atomic.Int64
}

// Calls is how many times the agent has called the model.
func (m *Model) Calls() int { return int(m.calls.Load()) }

func (m *Model) Name() string { return "standin" }

func (m *Model) Capabilities() model.Capabilities { return model.Capabilities{} }

func (m *Model) GenerateContent(ctx context.Context, req *model.LLMRequest, stream bool) iter.Seq2[*model.LLMResponse, error] {
	return func(yield func(*model.LLMResponse, error) bool) {
		m.calls.Add(1)
		yield(&model.LLMResponse{Content: m.Reply(req)}, nil)
	}
}

// Say is a reply made of plain text.
func Say(text string) *genai.Content {
	return genai.NewContentFromText(text, genai.RoleModel)
}

// Call is a reply that asks for a tool to be run.
func Call(name string, args map[string]any) *genai.Content {
	return genai.NewContentFromParts([]*genai.Part{genai.NewPartFromFunctionCall(name, args)}, genai.RoleModel)
}

// LastText is the text of the last message in the request, or "".
func LastText(req *model.LLMRequest) string {
	if len(req.Contents) == 0 {
		return ""
	}
	last := req.Contents[len(req.Contents)-1]
	for _, p := range last.Parts {
		if p.Text != "" {
			return p.Text
		}
	}
	return ""
}

// ToolResult is what a tool sent back, if the last message in the request is a
// tool result.
func ToolResult(req *model.LLMRequest) (map[string]any, bool) {
	if len(req.Contents) == 0 {
		return nil, false
	}
	last := req.Contents[len(req.Contents)-1]
	for _, p := range last.Parts {
		if p.FunctionResponse != nil {
			return p.FunctionResponse.Response, true
		}
	}
	return nil, false
}
