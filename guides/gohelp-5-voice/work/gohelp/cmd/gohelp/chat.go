package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"

	"gohelp/internal/claude"
)

// chat is a conversation: the history is kept between lines. Ctrl-C stops the answer that is running; at the
// prompt it ends the chat.
//
//	/cost   what the conversation has cost so far
//	/reset  forget the conversation
//	/quit   leave (so does end of input)
func chat(ctx context.Context, args []string, e env) int {
	fs := flag.NewFlagSet("chat", flag.ContinueOnError)
	fs.SetOutput(e.err)
	var o options
	o.register(fs)
	if err := fs.Parse(args); err != nil {
		return 2
	}
	out, stderr := newPrinter(e.out), newPrinter(e.err)
	term := newTerminal(e.in, out, e.echo)
	a, err := build(ctx, e, &o, out, term, stderr)
	if err != nil {
		fmt.Fprintln(stderr, "gohelp:", err)
		return 1
	}
	defer a.close()

	for {
		out.ensureNewline()
		fmt.Fprint(out, "you> ")
		line, err := readOrInterrupt(ctx, term, e)
		if errors.Is(err, io.EOF) || errors.Is(err, context.Canceled) {
			fmt.Fprintln(out)
			return 0
		}
		if err != nil {
			return reportFailure(stderr, a.session.Usage(), err)
		}
		switch line = strings.TrimSpace(line); line {
		case "":
			continue
		case "/quit", "/exit":
			return 0
		case "/cost":
			fmt.Fprintf(out, "%s\n", claude.Summary(a.model, a.session.Usage()))
			continue
		case "/reset":
			a.session.Reset()
			fmt.Fprintln(out, "(conversation forgotten)")
			continue
		}
		actx, stop := cancelOnInterrupt(ctx, e.interrupts)
		_, err = a.session.Answer(actx, line, func(d string) { fmt.Fprint(out, d) })
		stop()
		out.ensureNewline()
		if err != nil && ctx.Err() != nil {
			return reportFailure(stderr, a.session.Usage(), err)
		}
		if err != nil { // this answer failed or was interrupted; the conversation goes on
			reportFailure(stderr, a.session.Usage(), err)
		}
	}
}

// readOrInterrupt waits for a line; Ctrl-C at the prompt ends the chat.
func readOrInterrupt(ctx context.Context, term *terminal, e env) (string, error) {
	ctx, stop := cancelOnInterrupt(ctx, e.interrupts)
	defer stop()
	return term.readLine(ctx)
}
