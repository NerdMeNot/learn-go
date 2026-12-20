// Package mcp is a small Model Context Protocol client and server over stdio, written by hand against the
// spec: newline-delimited JSON-RPC 2.0 messages on a pipe. It does tools and nothing else (no resources,
// prompts, sampling, roots, HTTP transport or authorization).
//
// Revisions. The handshake this package speaks is the one of the 2025-11-25 spec revision (initialize,
// notifications/initialized, then requests), and a server answers it with whatever version in Supported the
// client asked for. The newer 2026-07-28 revision drops the handshake: every request carries its protocol
// version in params._meta, and a client may begin with server/discover. The server side answers that style too
// (see server.go), copied from what the official Go SDK's server sends for the same requests; the client
// side does not use it. Servers do not have to be written like this: the official SDK
// (github.com/modelcontextprotocol/go-sdk) does all of it for you, and README.md compares the options.
package mcp

import (
	"encoding/json"
	"fmt"
	"strings"
)

// Supported are the protocol versions the server will answer an initialize with, newest first. The tools
// part of the protocol (initialize, ping, tools/list, tools/call, notifications/cancelled) is the same
// shape in all of them as far as this package uses it; that is a reading, not a test against each revision.
var Supported = []string{"2025-11-25", "2025-06-18", "2025-03-26", "2024-11-05"}

// ClientVersion is the protocol version the client asks for.
const ClientVersion = "2025-11-25"

const (
	metaVersion = "io.modelcontextprotocol/protocolVersion"
	metaServer  = "io.modelcontextprotocol/serverInfo"
)

// JSON-RPC error codes.
const (
	CodeParseError     = -32700
	CodeInvalidRequest = -32600
	CodeMethodNotFound = -32601
	CodeInvalidParams  = -32602
	CodeInternal       = -32603
)

// RPCError is a protocol error: the request itself was broken (no such tool, bad parameters). It is not
// what a tool that fails reports: that is a CallResult with IsError set, an ordinary successful reply.
type RPCError struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data,omitempty"`
}

func (e *RPCError) Error() string { return fmt.Sprintf("mcp error %d: %s", e.Code, e.Message) }

// message is any JSON-RPC message. A request has Method and ID, a notification has Method and no ID, a
// response has ID and Result or Error.
type message struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method,omitempty"`
	Params  json.RawMessage `json:"params,omitempty"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *RPCError       `json:"error,omitempty"`
}

func (m message) hasID() bool { return len(m.ID) > 0 && string(m.ID) != "null" }

// Tool is one entry of a tools/list reply.
type Tool struct {
	Name        string          `json:"name"`
	Description string          `json:"description,omitempty"`
	InputSchema json.RawMessage `json:"inputSchema"`
	Annotations *Annotations    `json:"annotations,omitempty"`
}

// Annotations are hints from a server about a tool. A client must treat them as untrusted unless it trusts the server.
type Annotations struct {
	ReadOnlyHint    *bool `json:"readOnlyHint,omitempty"`
	DestructiveHint *bool `json:"destructiveHint,omitempty"`
	IdempotentHint  *bool `json:"idempotentHint,omitempty"`
	OpenWorldHint   *bool `json:"openWorldHint,omitempty"`
}

// ReadOnly reports whether the server says the tool only reads.
func (t Tool) ReadOnly() bool {
	return t.Annotations != nil && t.Annotations.ReadOnlyHint != nil && *t.Annotations.ReadOnlyHint
}

// Content is one piece of a tool's result. Only text is understood; other kinds (image, audio, resource)
// are kept as their type name.
type Content struct {
	Type string `json:"type"`
	Text string `json:"text,omitempty"`
}

// CallResult is what tools/call returns. IsError means the tool ran and failed: the words are for whoever
// is reading, which in real use is the model, and it may try again with something better.
type CallResult struct {
	Content []Content `json:"content"`
	IsError bool      `json:"isError,omitempty"`
}

// Text joins the text pieces; a piece of another kind becomes "[image]" and so on.
func (r CallResult) Text() string {
	var parts []string
	for _, c := range r.Content {
		if c.Type == "text" {
			parts = append(parts, c.Text)
		} else {
			parts = append(parts, "["+c.Type+" omitted]")
		}
	}
	return strings.Join(parts, "\n")
}

// ServerInfo says who a server is.
type ServerInfo struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}
