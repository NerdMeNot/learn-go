package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"gohelp/internal/agent"
	"gohelp/internal/claude"
	"gohelp/internal/rag"
	"gohelp/internal/tools"
)

const systemPrompt = "You are gohelp, an assistant that lives in a Go repository and helps the person who runs it. " +
	"You can look at the project's files, edit them and run commands in the project folder through your tools. " +
	"Look before you change anything. When a test fails, find out why and fix the code it tests; do not change a test " +
	"to make it pass unless you were asked to. Check your work by running the tests again. Answer briefly and concretely."

// options are the flags every command shares. Later steps add their own here, and a line to build() below.
type options struct {
	model      string
	maxTokens  int
	tries      int
	timeouts   claude.Timeouts
	dir        string
	yes        bool
	noTools    bool
	turns      int
	cmdTimeout time.Duration
	mcp        serverList
	rag        ragOptions
}

func (o *options) register(fs *flag.FlagSet) {
	o.timeouts = claude.DefaultTimeouts()
	fs.StringVar(&o.model, "model", claude.DefaultModel, "model id")
	fs.IntVar(&o.maxTokens, "max-tokens", 4096, "the longest reply to accept, per request")
	fs.IntVar(&o.tries, "tries", 4, "attempts per request, the first one included")
	fs.DurationVar(&o.timeouts.Header, "header", o.timeouts.Header, "give up if the response headers take longer than this")
	fs.DurationVar(&o.timeouts.Idle, "idle", o.timeouts.Idle, "give up if a stream that has started goes quiet for this long")
	fs.DurationVar(&o.timeouts.Total, "total", o.timeouts.Total, "give up on one request, retries included, after this long")
	fs.StringVar(&o.dir, "C", ".", "the project folder: files outside it cannot be read or changed")
	fs.BoolVar(&o.yes, "y", false, "say yes to every edit and command without asking (only where nothing can be harmed)")
	fs.BoolVar(&o.noTools, "no-tools", false, "answer from the model alone: no files, no commands")
	fs.IntVar(&o.turns, "turns", 25, "the most requests one question may take")
	fs.DurationVar(&o.cmdTimeout, "cmd-timeout", 60*time.Second, "kill a command that runs longer than this")
	o.rag.register(fs, false)
	fs.Var(&o.mcp, "mcp", `start an MCP server ("path args...") and offer its tools; repeat for more servers`)
}

// assistant is a session plus what has to be closed when the program is done with it.
type assistant struct {
	session *agent.Session
	model   string
	close   func()
}

// build wires the client, the tools and the session together.
func build(ctx context.Context, e env, o *options, out *printer, term *terminal, stderr *printer) (*assistant, error) {
	client, err := claude.NewFromEnv()
	if err != nil {
		return nil, err
	}
	client.Timeouts = o.timeouts
	client.Retry.MaxAttempts = o.tries
	client.OnRetry = func(e claude.RetryEvent) {
		stderr.ensureNewline()
		fmt.Fprintf(stderr, "attempt %d failed: %v\n  trying again in %s\n", e.Attempt, e.Err, e.Why)
	}

	a := &assistant{model: o.model, close: func() {}}
	cfg := agent.Config{
		Client:    client,
		Model:     o.model,
		MaxTokens: o.maxTokens,
		System:    systemPrompt,
		Confirm:   term.confirm,
		Hooks:     out.hooks(),
		MaxTurns:  o.turns,
	}
	if o.yes {
		cfg.Confirm = agent.ApproveAll
	}
	if !o.noTools {
		abs, err := filepath.Abs(o.dir)
		if err != nil {
			return nil, err
		}
		root, err := os.OpenRoot(abs) // everything the file tools do goes through this
		if err != nil {
			return nil, err
		}
		a.close = func() { root.Close() }
		cfg.Tools = agent.NewRegistry(tools.New(root, abs, tools.RunOptions{Timeout: o.cmdTimeout})...)
	}
	if len(o.mcp) > 0 {
		// The servers' tools join the registry and are handled by the same loop. Their log lines go to stderr.
		remote, stopServers, err := startServers(ctx, o.mcp, o.cmdTimeout, &lockedWriter{w: e.err})
		if err != nil {
			a.close()
			return nil, err
		}
		prev := a.close
		a.close = func() { stopServers(); prev() }
		if cfg.Tools == nil {
			cfg.Tools = agent.NewRegistry()
		}
		for _, t := range remote {
			if err := cfg.Tools.Add(t); err != nil {
				a.close()
				return nil, err
			}
		}
	}
	if o.rag.index != "" {
		ix, closeIx, err := o.rag.openIndex(ctx)
		if err != nil {
			a.close()
			return nil, err
		}
		prev := a.close
		a.close = func() { closeIx(); prev() }
		mode, err := rag.ParseMode(o.rag.search)
		if err != nil {
			a.close()
			return nil, err
		}
		if cfg.Tools == nil {
			cfg.Tools = agent.NewRegistry()
		}
		if err := cfg.Tools.Add(rag.SearchTool{Index: ix, Mode: mode}); err != nil {
			a.close()
			return nil, err
		}
	}
	a.session = agent.NewSession(cfg)
	return a, nil
}

// cancelOnInterrupt returns a context that ends when ctx does or when Ctrl-C arrives, whichever is first.
func cancelOnInterrupt(ctx context.Context, interrupts <-chan os.Signal) (context.Context, func()) {
	ctx, cancel := context.WithCancelCause(ctx)
	done := make(chan struct{})
	go func() {
		select {
		case <-interrupts:
			cancel(context.Canceled)
		case <-ctx.Done():
		case <-done:
		}
	}()
	return ctx, func() { close(done); cancel(nil) }
}

// reportFailure prints why an answer did not complete, and returns the exit code.
func reportFailure(stderr *printer, usage claude.Usage, err error) int {
	stderr.ensureNewline()
	if errors.Is(err, context.Canceled) {
		fmt.Fprintln(stderr, "stopped by Ctrl-C.")
		if usage.InputTokens > 0 {
			fmt.Fprintf(stderr, "input_tokens=%d so far; the output count of a cut stream never arrives\n", usage.InputTokens)
		}
		return 130
	}
	fmt.Fprintln(stderr, "gohelp:", err)
	return 1
}
