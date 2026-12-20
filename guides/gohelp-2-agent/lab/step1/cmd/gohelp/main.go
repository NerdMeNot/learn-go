// gohelp is an assistant that lives in your Go repo. This is step 1: it can answer a question.
//
//	gohelp ask "what is a goroutine?"
//
// ANTHROPIC_API_KEY and ANTHROPIC_BASE_URL say who to ask. Point the base URL at fakeclaude to run
// without a model.
package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	// Ctrl-C cancels this context instead of killing the program, so the request is cut cleanly
	// and we get to say what it cost so far.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	code := run(ctx, os.Args[1:], os.Stdin, os.Stdout, os.Stderr)
	stop()
	os.Exit(code)
}

func run(ctx context.Context, args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) > 0 && args[0] == "ask" {
		return ask(ctx, args[1:], stdin, stdout, stderr)
	}
	fmt.Fprintln(stderr, `usage: gohelp ask [flags] "question"`)
	return 2
}
