// Package fake is a stand-in for api.anthropic.com. There is no model in it.
//
// It speaks the wire format of POST /v1/messages: the JSON reply, the server-sent
// events (text blocks and tool_use blocks), usage, stop_reason, and the error shapes.
// What it answers is read from a Scenario, one Turn per request, so a page can say
// exactly what the "model" will do. A Turn can also misbehave on purpose (a Fault):
// a 429 with retry-after, a 529, a stream that stalls or is cut mid-sentence, a tool
// call that is cut off, a tool call that never ends.
//
// The package is used two ways: the fakeclaude command serves it on a port, and the
// tests of every gohelp step serve it in-process with httptest.
package fake

import (
	"embed"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Scenario is a script for the whole conversation.
type Scenario struct {
	Name string `json:"name,omitempty"`
	// Turns[i] answers the i-th request that reaches the server (a request refused for
	// arriving inside an enforced retry-after window does not use up a turn).
	Turns []Turn `json:"turns"`
	// RepeatLast answers every request after the last turn with the last turn again.
	// Without it, a request after the script has run out gets a 500 that says so.
	RepeatLast bool `json:"repeat_last,omitempty"`
	// GapMs is the pause between two text deltas. A Turn can override it.
	GapMs *int `json:"gap_ms,omitempty"`
}

// Turn is one reply.
type Turn struct {
	Text       string    `json:"text,omitempty"`
	Tools      []ToolUse `json:"tools,omitempty"` // tool_use blocks, after the text
	StopReason string    `json:"stop_reason,omitempty"`
	Usage      *Usage    `json:"usage,omitempty"` // fields that are set replace the estimate
	GapMs      *int      `json:"gap_ms,omitempty"`
	Fault      *Fault    `json:"fault,omitempty"`
	// Expect makes the scenario check what the client sent. A request that does not
	// match is answered with a 400, so a wrong client fails loudly.
	Expect *Expect `json:"expect,omitempty"`
}

// ToolUse is a tool_use block.
type ToolUse struct {
	ID    string          `json:"id,omitempty"` // toolu_fake01, toolu_fake02, ... when empty
	Name  string          `json:"name"`
	Input json.RawMessage `json:"input,omitempty"` // a JSON object; {} when empty
}

// Usage holds token counts. A nil field means "use the estimate".
type Usage struct {
	InputTokens              *int `json:"input_tokens,omitempty"`
	OutputTokens             *int `json:"output_tokens,omitempty"`
	CacheCreationInputTokens *int `json:"cache_creation_input_tokens,omitempty"`
	CacheReadInputTokens     *int `json:"cache_read_input_tokens,omitempty"`
}

// Expect is what a turn requires of the request that asks for it.
type Expect struct {
	// LastMessageContains must appear in the JSON of the last message sent.
	LastMessageContains string `json:"last_message_contains,omitempty"`
	// ToolsOffered must all be among the names in the request's "tools".
	ToolsOffered []string `json:"tools_offered,omitempty"`
	// Messages, when set, is the exact number of messages in the request.
	Messages *int `json:"messages,omitempty"`
}

// Fault is a way for a turn to go wrong. Kind is one of:
//
//	rate_limit       429 rate_limit_error with retry-after: RetryAfter (Enforce: refuse early retries too)
//	overloaded       529 overloaded_error, no retry-after
//	server_error     500 api_error (ShouldRetry=false adds x-should-retry: false)
//	spend_limit      429 rate_limit_error, error_code enforced_spend_limit_reached, no retry-after
//	http             Status/Type/Message as given (504 timeout_error, 413, ...)
//	early_error      200, then an overloaded_error event before any text
//	midstream_error  200, AfterChunks deltas, then an overloaded_error event
//	cut              200, AfterChunks deltas, then the connection is closed with no error event
//	stall            200, AfterChunks deltas, then silence for ForMs (the connection stays open)
//	slow             the whole text takes Seconds, spread evenly over the deltas
//	slow_headers     nothing at all (not even headers) for ForMs, then a normal reply
//	malformed_tool   a tool_use whose JSON input is cut off (stop_reason max_tokens)
//	endless_tool     a tool_use whose input never stops arriving (until the client leaves or ForMs)
//	lose             read the request, then close the connection without answering
type Fault struct {
	Kind        string  `json:"kind"`
	AfterChunks int     `json:"after_chunks,omitempty"`
	RetryAfter  int     `json:"retry_after,omitempty"` // seconds
	Enforce     bool    `json:"enforce,omitempty"`
	ForMs       int     `json:"for_ms,omitempty"`
	Seconds     float64 `json:"seconds,omitempty"`
	Status      int     `json:"status,omitempty"`
	Type        string  `json:"type,omitempty"`
	Message     string  `json:"message,omitempty"`
	ShouldRetry *bool   `json:"should_retry,omitempty"`
}

// Helpers for writing scenarios in Go (tests).

// Say is a turn that only talks.
func Say(text string) Turn { return Turn{Text: text} }

// Use is a turn that calls tools (and may say something first).
func Use(text string, tools ...ToolUse) Turn { return Turn{Text: text, Tools: tools} }

// Tool builds a tool_use block; input is any value json can marshal.
func Tool(name string, input any) ToolUse {
	b, err := json.Marshal(input)
	if err != nil {
		panic(err)
	}
	if string(b) == "null" { // Tool("x", nil): no arguments
		b = []byte("{}")
	}
	return ToolUse{Name: name, Input: b}
}

// Fail is a turn that goes wrong in the given way.
func Fail(f Fault) Turn { return Turn{Fault: &f} }

// With returns t with a fault attached (the turn's text is what the fault interrupts).
func (t Turn) With(f Fault) Turn { t.Fault = &f; return t }

//go:embed scenarios/*.json
var builtin embed.FS

// Builtin loads one of the scenarios that ship with fakeclaude, by name (see Builtins).
func Builtin(name string) (Scenario, error) {
	b, err := builtin.ReadFile("scenarios/" + name + ".json")
	if err != nil {
		return Scenario{}, fmt.Errorf("no built-in scenario %q (have: %s)", name, strings.Join(Builtins(), ", "))
	}
	return parse(b, name)
}

// Builtins lists the built-in scenario names.
func Builtins() []string {
	ents, _ := builtin.ReadDir("scenarios")
	var names []string
	for _, e := range ents {
		names = append(names, strings.TrimSuffix(e.Name(), ".json"))
	}
	return names
}

// Load reads a scenario from a file, or "builtin:name".
func Load(path string) (Scenario, error) {
	if name, ok := strings.CutPrefix(path, "builtin:"); ok {
		return Builtin(name)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return Scenario{}, err
	}
	return parse(b, path)
}

func parse(b []byte, name string) (Scenario, error) {
	var sc Scenario
	dec := json.NewDecoder(strings.NewReader(string(b)))
	dec.DisallowUnknownFields() // a typo in a scenario should not silently do nothing
	if err := dec.Decode(&sc); err != nil {
		return sc, fmt.Errorf("scenario %s: %w", name, err)
	}
	if sc.Name == "" {
		sc.Name = name
	}
	return sc, nil
}

// Script parses the short form "ok,429:2,529,midstream", one word per request:
//
//	ok          a normal answer
//	429:N       rate_limit, retry-after N (429:N! also refuses early retries)
//	529         overloaded
//	500no       server_error with x-should-retry: false
//	spend       spend_limit
//	early       early_error
//	midstream   midstream_error after 3 chunks
//	cut         cut after 3 chunks
//	stall       stall after 3 chunks
//	lose        lose
//
// Every "ok" is the same short text answer.
func Script(s string) (Scenario, error) {
	sc := Scenario{Name: "script:" + s, RepeatLast: true}
	for _, w := range strings.Split(s, ",") {
		w = strings.TrimSpace(w)
		var t Turn
		switch {
		case w == "" || w == "ok":
			t = Say("Hello from fakeclaude, a stand-in server. There is no model here.")
		case strings.HasPrefix(w, "429:"):
			rest := strings.TrimPrefix(w, "429:")
			n, err := strconv.Atoi(strings.TrimSuffix(rest, "!"))
			if err != nil {
				return sc, fmt.Errorf("bad step %q", w)
			}
			t = Fail(Fault{Kind: "rate_limit", RetryAfter: n, Enforce: strings.HasSuffix(rest, "!")})
		case w == "529":
			t = Fail(Fault{Kind: "overloaded"})
		case w == "500no":
			f := false
			t = Fail(Fault{Kind: "server_error", ShouldRetry: &f})
		case w == "spend":
			t = Fail(Fault{Kind: "spend_limit"})
		case w == "early":
			t = Fail(Fault{Kind: "early_error"})
		case w == "midstream", w == "cut", w == "stall":
			kind := map[string]string{"midstream": "midstream_error", "cut": "cut", "stall": "stall"}[w]
			t = Say("Hello from fakeclaude, a stand-in server. There is no model here.").
				With(Fault{Kind: kind, AfterChunks: 3, ForMs: 60000})
		case w == "lose":
			t = Fail(Fault{Kind: "lose"})
		default:
			return sc, fmt.Errorf("unknown step %q", w)
		}
		sc.Turns = append(sc.Turns, t)
	}
	return sc, nil
}
