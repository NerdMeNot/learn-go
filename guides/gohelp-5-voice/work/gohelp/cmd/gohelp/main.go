// gohelp is an assistant that lives in your Go repo. You ask it things; it answers by reading your
// code and running your tests, and it asks before it changes or runs anything.
//
//	gohelp ask  [flags] "question"     one question, then exit
//	gohelp chat [flags]                a conversation
//	gohelp mcp tools -- SERVER ARGS    list what an MCP server offers
//	gohelp talk [flags]                each input line is something said aloud; a new line interrupts the answer
//	gohelp call [flags] SCRIPT         a recorded caller rings gohelp (ask, interrupt, cough) and reports what the call was like
//	gohelp index [flags] DIR           index the .md files of DIR for search_docs
//	gohelp eval [flags]                score search on the frozen questions
//
// ask and chat take -mcp "SERVER ARGS" (repeatable) for a server's tools, and -index FILE for a search_docs tool.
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
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM)
	// Ctrl-C does not cancel everything: it cancels what is running. That is the command's call.
	interrupts := make(chan os.Signal, 1)
	signal.Notify(interrupts, os.Interrupt)
	code := run(ctx, os.Args[1:], newEnv(os.Stdin, os.Stdout, os.Stderr, interrupts))
	stop()
	os.Exit(code)
}

// env is everything a command touches outside its own flags, so that tests can supply their own.
type env struct {
	in         io.Reader
	out, err   io.Writer
	interrupts <-chan os.Signal
	echo       bool // repeat typed answers, because a pipe does not echo them
}

func newEnv(in io.Reader, out, err io.Writer, interrupts <-chan os.Signal) env {
	echo := true
	if f, ok := in.(*os.File); ok {
		if fi, e := f.Stat(); e == nil && fi.Mode()&os.ModeCharDevice != 0 {
			echo = false // a terminal echoes by itself
		}
	}
	return env{in, out, err, interrupts, echo}
}

func run(ctx context.Context, args []string, e env) int {
	if len(args) > 0 {
		switch args[0] {
		case "ask":
			return ask(ctx, args[1:], e)
		case "chat":
			return chat(ctx, args[1:], e)
		case "talk":
			return talkCmd(ctx, args[1:], e)
		case "call":
			return callCmd(ctx, args[1:], e)
		case "index":
			return indexCmd(ctx, args[1:], e)
		case "eval":
			return evalCmd(ctx, args[1:], e)
		case "mcp":
			return mcpCmd(ctx, args[1:], e)
		}
	}
	fmt.Fprintln(e.err, "usage: gohelp ask [flags] \"question\"\n       gohelp chat [flags]\n       gohelp mcp tools -- SERVER [ARGS...]\n       gohelp talk [flags]\n       gohelp call [flags] ask|interrupt|cough\n       gohelp index [flags] DIR\n       gohelp eval [flags]")
	return 2
}
