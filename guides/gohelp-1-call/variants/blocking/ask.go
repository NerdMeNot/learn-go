package main

import (
	"context"
	"fmt"
	"io"
	"strings"
	"time"

	"gohelp/internal/claude"
)

// ask, first version: one blocking call. Nothing is printed until the whole answer exists.
func ask(ctx context.Context, args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	question := strings.Join(args, " ")
	c, err := claude.NewFromEnv()
	if err != nil {
		fmt.Fprintln(stderr, "gohelp:", err)
		return 1
	}
	start := time.Now()
	resp, err := c.Complete(ctx, claude.Request{
		MaxTokens: 1024,
		Messages:  []claude.Message{claude.User(question)},
	})
	if err != nil {
		fmt.Fprintln(stderr, "gohelp:", err)
		return 1
	}
	fmt.Fprintln(stdout, resp.Text())
	fmt.Fprintf(stderr, "(nothing was on the screen for %s)\n", time.Since(start).Round(time.Second))
	return 0
}
