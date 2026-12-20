// Package fake is a stand-in for a chat model. It answers from a script you
// give it, so nothing here talks to an API and no key is needed.
package fake

import (
	"context"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
)

// Model implements model.ToolCallingChatModel. Script is called with the whole
// conversation and the tools the caller offered, and returns the next message.
type Model struct {
	Script func(history []*schema.Message, tools []*schema.ToolInfo) *schema.Message
}

func (m *Model) Generate(ctx context.Context, input []*schema.Message, opts ...model.Option) (*schema.Message, error) {
	tools := model.GetCommonOptions(nil, opts...).Tools
	return m.Script(input, tools), nil
}

func (m *Model) Stream(ctx context.Context, input []*schema.Message, opts ...model.Option) (*schema.StreamReader[*schema.Message], error) {
	msg, err := m.Generate(ctx, input, opts...)
	if err != nil {
		return nil, err
	}
	return schema.StreamReaderFromArray([]*schema.Message{msg}), nil
}

func (m *Model) WithTools(tools []*schema.ToolInfo) (model.ToolCallingChatModel, error) {
	return m, nil
}

// Call builds an assistant message that asks for one tool call.
func Call(id, name, args string) *schema.Message {
	return schema.AssistantMessage("", []schema.ToolCall{{
		ID:       id,
		Type:     "function",
		Function: schema.FunctionCall{Name: name, Arguments: args},
	}})
}

// Last returns the final message of the conversation.
func Last(history []*schema.Message) *schema.Message {
	return history[len(history)-1]
}
