package main

import (
	"context"
	"flag"
	"fmt"
	"strings"

	"gohelp/internal/claude"
)

// ask answers one question, streaming the answer to stdout and the cost to stderr.
func ask(ctx context.Context, args []string, e env) int {
	fs := flag.NewFlagSet("ask", flag.ContinueOnError)
	fs.SetOutput(e.err)
	var o options
	o.register(fs)
	if err := fs.Parse(args); err != nil {
		return 2
	}
	question := strings.TrimSpace(strings.Join(fs.Args(), " "))
	if question == "" {
		fmt.Fprintln(e.err, `usage: gohelp ask [flags] "question"`)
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

	ctx, stop := cancelOnInterrupt(ctx, e.interrupts)
	defer stop()
	_, err = a.session.Answer(ctx, question, func(d string) { fmt.Fprint(out, d) })
	out.ensureNewline()
	if err != nil {
		return reportFailure(stderr, a.session.Usage(), err)
	}
	fmt.Fprintf(stderr, "tokens: %s\n", claude.Summary(a.model, a.session.Usage()))
	return 0
}
