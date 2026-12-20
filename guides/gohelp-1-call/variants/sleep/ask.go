package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"
	"time"

	"gohelp/internal/claude"
)

const systemPrompt = "You are gohelp, an assistant that lives in a Go repository and helps the person who runs it. " +
	"Answer briefly and concretely. If you do not know, say so."

// ask streams one answer to stdout and prints what it cost to stderr.
func ask(ctx context.Context, args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("ask", flag.ContinueOnError)
	fs.SetOutput(stderr)
	t := claude.DefaultTimeouts()
	var (
		model     = fs.String("model", claude.DefaultModel, "model id")
		maxTokens = fs.Int("max-tokens", 1024, "the longest answer to accept")
		tries     = fs.Int("tries", 4, "attempts, the first one included")
	)
	fs.DurationVar(&t.Header, "header", t.Header, "give up if the response headers take longer than this")
	fs.DurationVar(&t.Idle, "idle", t.Idle, "give up if a stream that has started goes quiet for this long")
	fs.DurationVar(&t.Total, "total", t.Total, "give up on the whole call, retries included, after this long")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	question := strings.TrimSpace(strings.Join(fs.Args(), " "))
	if question == "" {
		fmt.Fprintln(stderr, `usage: gohelp ask [flags] "question"`)
		return 2
	}

	c, err := claude.NewFromEnv()
	if err != nil {
		fmt.Fprintln(stderr, "gohelp:", err)
		return 1
	}
	c.Timeouts = t
	c.Retry.MaxAttempts = *tries
	c.Retry.Sleep = func(_ context.Context, d time.Duration) error { time.Sleep(d); return nil } // a wait that cannot hear Ctrl-C
	c.OnRetry = func(e claude.RetryEvent) {
		fmt.Fprintf(stderr, "attempt %d failed: %v\n  trying again in %s\n", e.Attempt, e.Err, e.Why)
	}

	resp, err := c.Stream(ctx, claude.Request{
		Model:     *model,
		MaxTokens: *maxTokens,
		System:    systemPrompt,
		Messages:  []claude.Message{claude.User(question)},
	}, func(delta string) { fmt.Fprint(stdout, delta) })
	fmt.Fprintln(stdout)

	if err != nil {
		if errors.Is(err, context.Canceled) {
			fmt.Fprintln(stderr, "stopped by Ctrl-C.")
			if resp != nil && resp.Usage.InputTokens > 0 { // message_start said this much; the output count comes last
				fmt.Fprintf(stderr, "input_tokens=%d, and the output count never arrived because the stream was cut\n", resp.Usage.InputTokens)
			}
			return 130
		}
		fmt.Fprintln(stderr, "gohelp:", err)
		return 1
	}
	fmt.Fprintf(stderr, "tokens: %s\n", claude.Summary(*model, resp.Usage))
	return 0
}
