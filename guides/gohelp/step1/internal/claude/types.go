// Package claude is a client for Anthropic's Messages API, standard library only.
//
// It is written so that the agent loop of step 2 needs no changes here: messages hold
// typed content blocks (text, tool_use, tool_result) from the start, requests can offer
// tools, and a Response can be put straight back into the conversation as the assistant's turn.
package claude

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
)

const (
	// Version is the anthropic-version header, the current one on the docs' versions page, read 2026-12-18.
	Version = "2026-10-21"
	// DefaultModel is a current model id from the docs' pricing page, same day.
	DefaultModel   = "claude-sonnet-5-5"
	DefaultBaseURL = "https://api.anthropic.com"
)

// Block types.
const (
	TypeText       = "text"
	TypeToolUse    = "tool_use"
	TypeToolResult = "tool_result"
)

// Role says who spoke.
type Role string

const (
	RoleUser      Role = "user"
	RoleAssistant Role = "assistant"
)

// Message is one turn of the conversation. Its content is always a list of blocks.
type Message struct {
	Role    Role    `json:"role"`
	Content []Block `json:"content"`
}

// Block is one piece of a message. Which fields mean something depends on Type:
//
//	text         Text
//	tool_use     ID, Name, Input (a JSON object)
//	tool_result  ToolUseID, Content (text), IsError
//
// A block of a type this package does not know (thinking, server tool results, ...) is kept
// byte for byte and written back unchanged, because the API wants the assistant's turn back
// exactly as it sent it.
type Block struct {
	Type string

	Text string

	ID    string
	Name  string
	Input json.RawMessage

	ToolUseID string
	Content   string
	IsError   bool

	raw json.RawMessage // set only for block types we do not know
}

// Text makes a text block.
func Text(s string) Block { return Block{Type: TypeText, Text: s} }

// ToolResult makes the block that answers a tool_use. isError tells the model the tool failed.
func ToolResult(toolUseID, content string, isError bool) Block {
	return Block{Type: TypeToolResult, ToolUseID: toolUseID, Content: content, IsError: isError}
}

// User makes a user message holding one text block.
func User(text string) Message { return Message{RoleUser, []Block{Text(text)}} }

// UserBlocks makes a user message from blocks. tool_result blocks must come first.
func UserBlocks(blocks ...Block) Message { return Message{RoleUser, blocks} }

// Assistant makes an assistant message from blocks.
func Assistant(blocks ...Block) Message { return Message{RoleAssistant, blocks} }

// MarshalJSON writes the block the way the API wants it.
func (b Block) MarshalJSON() ([]byte, error) {
	if b.raw != nil {
		return b.raw, nil
	}
	switch b.Type {
	case TypeText:
		return json.Marshal(struct {
			Type string `json:"type"`
			Text string `json:"text"`
		}{b.Type, b.Text})
	case TypeToolUse:
		input := b.Input
		if len(input) == 0 {
			input = json.RawMessage(`{}`) // tool_use must always carry an input object
		}
		return json.Marshal(struct {
			Type  string          `json:"type"`
			ID    string          `json:"id"`
			Name  string          `json:"name"`
			Input json.RawMessage `json:"input"`
		}{b.Type, b.ID, b.Name, input})
	case TypeToolResult:
		return json.Marshal(struct {
			Type      string `json:"type"`
			ToolUseID string `json:"tool_use_id"`
			Content   string `json:"content"`
			IsError   bool   `json:"is_error,omitempty"`
		}{b.Type, b.ToolUseID, b.Content, b.IsError})
	}
	return nil, fmt.Errorf("claude: cannot write a block of type %q", b.Type)
}

// UnmarshalJSON reads a block, keeping the bytes of types it does not know.
func (b *Block) UnmarshalJSON(data []byte) error {
	var head struct {
		Type string `json:"type"`
	}
	if err := json.Unmarshal(data, &head); err != nil {
		return err
	}
	*b = Block{Type: head.Type}
	switch head.Type {
	case TypeText:
		var v struct {
			Text string `json:"text"`
		}
		if err := json.Unmarshal(data, &v); err != nil {
			return err
		}
		b.Text = v.Text
	case TypeToolUse:
		var v struct {
			ID    string          `json:"id"`
			Name  string          `json:"name"`
			Input json.RawMessage `json:"input"`
		}
		if err := json.Unmarshal(data, &v); err != nil {
			return err
		}
		b.ID, b.Name, b.Input = v.ID, v.Name, v.Input
	case TypeToolResult:
		var v struct {
			ToolUseID string          `json:"tool_use_id"`
			Content   json.RawMessage `json:"content"`
			IsError   bool            `json:"is_error"`
		}
		if err := json.Unmarshal(data, &v); err != nil {
			return err
		}
		b.ToolUseID, b.IsError = v.ToolUseID, v.IsError
		var s string
		if json.Unmarshal(v.Content, &s) == nil {
			b.Content = s
		} else {
			b.Content = string(v.Content)
		}
	default:
		b.raw = bytes.Clone(data)
	}
	return nil
}

// ToolDef describes a tool the model may ask for. InputSchema is a JSON Schema for the arguments.
type ToolDef struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	InputSchema json.RawMessage `json:"input_schema"`
}

// Request is what we ask for. Zero fields take the client's defaults.
type Request struct {
	Model     string
	MaxTokens int
	System    string
	Messages  []Message
	Tools     []ToolDef
}

// Response is what came back. When a call fails part-way, the Response returned beside the error
// holds what had arrived: the text so far, and the usage the stream had reported.
type Response struct {
	ID         string
	Model      string
	RequestID  string // the request-id header: quote it when you ask the API's support for help
	Content    []Block
	StopReason string // end_turn, tool_use, max_tokens, ...
	Usage      Usage
}

// Text joins the text blocks.
func (r *Response) Text() string {
	var b strings.Builder
	for _, blk := range r.Content {
		if blk.Type == TypeText {
			b.WriteString(blk.Text)
		}
	}
	return b.String()
}

// ToolUses returns the tool_use blocks, in order.
func (r *Response) ToolUses() []Block {
	var out []Block
	for _, blk := range r.Content {
		if blk.Type == TypeToolUse {
			out = append(out, blk)
		}
	}
	return out
}

// Message is the assistant turn to append to the conversation before sending tool results.
func (r *Response) Message() Message { return Message{RoleAssistant, r.Content} }
