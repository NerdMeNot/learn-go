// Package agent is the loop: send the conversation, run whatever tools the model asked for, add what
// happened to the conversation, send it all again, until the model stops asking.
//
// The model never runs anything. It asks, in JSON; this package decides whether to do it.
package agent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"

	"gohelp/internal/claude"
)

// Tool is something the model may ask for.
type Tool interface {
	Name() string
	Description() string // what it does and when to use it: the only thing the model reads before choosing
	Schema() json.RawMessage
	// Run does the work. The input is whatever the model sent: it may not match Schema, and it is
	// untrusted. An error is not fatal: it goes back to the model as a failed tool_result.
	Run(ctx context.Context, input json.RawMessage) (string, error)
}

// Previewer is implemented by tools that change something or run something. Preview describes, in
// plain text, what Run is about to do (a diff, a command line). Having one is what makes the Confirm
// hook ask before Run.
type Previewer interface {
	Preview(input json.RawMessage) (string, error)
}

// Describer is optional: a short phrase for what this call is about ("comments.go", "go test ./..."),
// for showing the person what is going on.
type Describer interface {
	Describe(input json.RawMessage) string
}

// Registry is the set of tools on offer. The order they were added in is the order the model sees.
type Registry struct {
	tools map[string]Tool
	order []string
}

// NewRegistry makes a registry. It panics on a duplicate name: that is a programming error.
func NewRegistry(tools ...Tool) *Registry {
	r := &Registry{tools: map[string]Tool{}}
	for _, t := range tools {
		if err := r.Add(t); err != nil {
			panic(err)
		}
	}
	return r
}

// Add registers a tool. Two tools with one name would be ambiguous for the model, so it is an error.
func (r *Registry) Add(t Tool) error {
	if t.Name() == "" {
		return errors.New("agent: a tool needs a name")
	}
	if _, dup := r.tools[t.Name()]; dup {
		return fmt.Errorf("agent: two tools are called %q", t.Name())
	}
	r.tools[t.Name()] = t
	r.order = append(r.order, t.Name())
	return nil
}

// Get finds a tool by name.
func (r *Registry) Get(name string) (Tool, bool) {
	if r == nil {
		return nil, false
	}
	t, ok := r.tools[name]
	return t, ok
}

// Names lists the tool names in the order they were added.
func (r *Registry) Names() []string {
	if r == nil {
		return nil
	}
	return append([]string(nil), r.order...)
}

// Defs is the list to put in a request's "tools".
func (r *Registry) Defs() []claude.ToolDef {
	if r == nil {
		return nil
	}
	var defs []claude.ToolDef
	for _, n := range r.order {
		t := r.tools[n]
		defs = append(defs, claude.ToolDef{Name: n, Description: t.Description(), InputSchema: t.Schema()})
	}
	return defs
}

// ConfirmRequest is what a person is asked to approve.
type ConfirmRequest struct {
	Tool    string
	What    string // the Describer's short phrase, or "" ("comments.go", "go test ./...")
	Preview string // what the tool is about to do, as its Previewer wrote it (a diff, a command line)
}

// ConfirmFunc decides whether a risky tool call may go ahead. It may block (on a person), and must
// return when ctx ends. An error stops the whole Answer; false only fails this one tool call, and the
// model is told that the user said no.
type ConfirmFunc func(ctx context.Context, r ConfirmRequest) (bool, error)

// DenyAll is what a nil Config.Confirm means: nothing risky runs unless somebody opted in.
func DenyAll(context.Context, ConfirmRequest) (bool, error) { return false, nil }

// ApproveAll says yes to everything. It exists for tests and for people who have put the agent
// somewhere it can do no harm. Do not make it a default.
func ApproveAll(context.Context, ConfirmRequest) (bool, error) { return true, nil }

// Streamer is the part of *claude.Client the loop uses. Tests can supply their own.
type Streamer interface {
	Stream(ctx context.Context, req claude.Request, onText func(delta string)) (*claude.Response, error)
}

// Hooks let a front end show what is happening. Every field is optional.
type Hooks struct {
	// OnToolStart is called before a tool runs (after it was confirmed), with Describer's phrase if the tool has one.
	OnToolStart func(name, what string)
	// OnToolEnd is called after, with what went back to the model. denied is true when the user said no.
	OnToolEnd func(name, output string, err error, denied bool)
}

// Config is everything a Session needs.
type Config struct {
	Client    Streamer
	Model     string // "" takes the client's
	MaxTokens int    // 0 takes the client's
	System    string
	Tools     *Registry
	Confirm   ConfirmFunc // nil means DenyAll
	Hooks     Hooks
	// MaxTurns stops a model that keeps asking for tools: a loop with no limit spends money for as
	// long as the model likes. Default 25.
	MaxTurns int
	// MaxResult is how many bytes of one tool's output go back to the model (head and tail kept,
	// middle cut). Default 20,000.
	MaxResult int
}

// Errors an Answer can end with.
var (
	ErrTooManyTurns = errors.New("the model was still asking for tools after the turn limit")
	ErrTruncated    = errors.New("the answer hit max_tokens")
)

// Session is a conversation. It keeps the history between calls to Answer.
//
// Answer is safe to call from several goroutines: they take turns. A call that arrives while
// another is running waits for it (or for its own context to end), which is what a voice front end
// wants: cancel the old answer, call Answer for the new question, and the new one starts as soon as
// the old one has unwound.
type Session struct {
	cfg Config
	sem chan struct{} // holds one token while an Answer runs

	mu      sync.Mutex // guards history and usage, so they can be read while an Answer runs
	history []claude.Message
	usage   claude.Usage
}

// NewSession starts an empty conversation.
func NewSession(cfg Config) *Session {
	if cfg.MaxTurns <= 0 {
		cfg.MaxTurns = 25
	}
	if cfg.MaxResult <= 0 {
		cfg.MaxResult = 20_000
	}
	if cfg.Confirm == nil {
		cfg.Confirm = DenyAll
	}
	return &Session{cfg: cfg, sem: make(chan struct{}, 1)}
}

// Answer adds the user's text to the conversation and runs the loop until the model is done. Text is
// passed to onDelta (which may be nil) as it arrives, across all the turns of the loop. The returned
// string is all the text the model wrote, the pieces from different turns joined by a newline.
//
// If Answer fails (including because ctx was cancelled), the conversation is exactly as it was before
// the call: nothing from this attempt is kept, because a history that ends in a tool_use with no
// tool_result is refused by the API. The returned string still holds the text that had arrived, and
// Usage still counts what the attempt cost.
func (s *Session) Answer(ctx context.Context, userText string, onDelta func(string)) (string, error) {
	select {
	case s.sem <- struct{}{}:
		defer func() { <-s.sem }()
	case <-ctx.Done():
		return "", context.Cause(ctx)
	}

	s.mu.Lock()
	msgs := append(append([]claude.Message(nil), s.history...), claude.User(userText))
	s.mu.Unlock()
	var texts []string
	text := func() string { return strings.Join(texts, "\n") }
	if onDelta == nil {
		onDelta = func(string) {}
	}

	for turn := 1; turn <= s.cfg.MaxTurns; turn++ {
		resp, err := s.cfg.Client.Stream(ctx, claude.Request{
			Model:     s.cfg.Model,
			MaxTokens: s.cfg.MaxTokens,
			System:    s.cfg.System,
			Messages:  msgs,
			Tools:     s.cfg.Tools.Defs(),
		}, onDelta)
		if resp != nil {
			s.mu.Lock()
			s.usage = s.usage.Add(resp.Usage) // spent, whether or not it worked
			s.mu.Unlock()
		}
		if err != nil {
			if resp != nil && resp.Text() != "" {
				texts = append(texts, resp.Text())
			}
			return text(), err
		}
		if t := resp.Text(); t != "" {
			texts = append(texts, t)
		}
		msgs = append(msgs, resp.Message())

		switch resp.StopReason {
		case "tool_use":
			results, err := s.runTools(ctx, resp.ToolUses())
			if err != nil {
				return text(), err
			}
			msgs = append(msgs, claude.UserBlocks(results...)) // tool results go back as a user message
		case "end_turn", "stop_sequence", "":
			s.mu.Lock()
			s.history = msgs
			s.mu.Unlock()
			return text(), nil
		case "max_tokens":
			return text(), ErrTruncated
		default: // refusal, pause_turn, ...: nothing this loop knows how to continue from
			return text(), fmt.Errorf("the model stopped with stop_reason %q", resp.StopReason)
		}
	}
	return text(), fmt.Errorf("%w (%d)", ErrTooManyTurns, s.cfg.MaxTurns)
}

// runTools answers every tool_use of one reply, in order, with one tool_result each.
func (s *Session) runTools(ctx context.Context, uses []claude.Block) ([]claude.Block, error) {
	var results []claude.Block
	for _, u := range uses {
		out, isErr, err := s.runTool(ctx, u)
		if err != nil {
			return nil, err
		}
		results = append(results, claude.ToolResult(u.ID, Clip(out, s.cfg.MaxResult), isErr))
		if ctx.Err() != nil { // do not send a result for a tool that was cut short
			return nil, context.Cause(ctx)
		}
	}
	return results, nil
}

// runTool runs one call. A tool that fails is not a failure of the loop: it becomes an is_error result
// that the model reads. The error return is only for the loop itself giving up (confirmation failed).
func (s *Session) runTool(ctx context.Context, u claude.Block) (out string, isErr bool, err error) {
	tool, ok := s.cfg.Tools.Get(u.Name)
	if !ok {
		names := strings.Join(sorted(s.cfg.Tools.Names()), ", ")
		msg := fmt.Sprintf("there is no tool called %q (the tools are: %s)", u.Name, names)
		s.end(u.Name, msg, errors.New(msg), false)
		return msg, true, nil
	}
	if p, risky := tool.(Previewer); risky {
		preview, perr := p.Preview(u.Input)
		if perr != nil {
			s.end(u.Name, "", perr, false)
			return perr.Error(), true, nil
		}
		what := ""
		if d, ok := tool.(Describer); ok {
			what = d.Describe(u.Input)
		}
		okay, cerr := s.cfg.Confirm(ctx, ConfirmRequest{Tool: u.Name, What: what, Preview: preview})
		if cerr != nil {
			return "", false, fmt.Errorf("asking for permission: %w", cerr)
		}
		if !okay {
			const no = "the user said no to this"
			s.end(u.Name, no, errors.New(no), true)
			return no, true, nil
		}
	}
	if s.cfg.Hooks.OnToolStart != nil {
		what := ""
		if d, ok := tool.(Describer); ok {
			what = d.Describe(u.Input)
		}
		s.cfg.Hooks.OnToolStart(u.Name, what)
	}
	out, rerr := safeRun(ctx, tool, u.Input)
	s.end(u.Name, out, rerr, false)
	if rerr != nil {
		// The failure goes to the model like any other result, with what the tool printed before it failed.
		if out != "" && !strings.HasSuffix(out, "\n") {
			out += "\n"
		}
		return out + rerr.Error(), true, nil
	}
	return out, false, nil
}

func (s *Session) end(name, out string, err error, denied bool) {
	if s.cfg.Hooks.OnToolEnd != nil {
		s.cfg.Hooks.OnToolEnd(name, out, err, denied)
	}
}

// safeRun turns a panic in a tool into an error: one bad tool should not end the conversation.
func safeRun(ctx context.Context, t Tool, input json.RawMessage) (out string, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("tool %s panicked: %v", t.Name(), r)
		}
	}()
	return t.Run(ctx, input)
}

func sorted(s []string) []string {
	s = append([]string(nil), s...)
	sort.Strings(s)
	return s
}

// Usage is what the conversation has cost so far, failed attempts included.
func (s *Session) Usage() claude.Usage {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.usage
}

// History returns a copy of the conversation.
func (s *Session) History() []claude.Message {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]claude.Message(nil), s.history...)
}

// Reset forgets the conversation (not the cost).
func (s *Session) Reset() {
	s.sem <- struct{}{} // not while an Answer is running: it would put its turn back on the history it was built on
	defer func() { <-s.sem }()
	s.mu.Lock()
	defer s.mu.Unlock()
	s.history = nil
}

// Clip stops one tool result from filling the conversation. It keeps the start and the end and cuts
// the middle, because the part that matters is usually at one end: a log has its newest line last, a
// compiler its summary, `go test -v` the failure after a screen of passes. Keeping only the start
// reliably keeps the wrong end.
func Clip(s string, limit int) string {
	if limit <= 0 || len(s) <= limit {
		return s
	}
	keep := limit / 2
	head, tail := s[:keep], s[len(s)-keep:]
	cut := len(s) - 2*keep
	return fmt.Sprintf("%s\n\n[... %d bytes cut from the middle ...]\n\n%s", strings.ToValidUTF8(head, ""), cut, strings.ToValidUTF8(tail, ""))
}
