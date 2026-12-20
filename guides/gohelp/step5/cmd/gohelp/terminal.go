package main

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"strings"

	"gohelp/internal/agent"
)

// terminal reads lines from the person. One goroutine owns the input for the whole run, and everything
// that wants a line (the chat prompt, an "allow?" question) takes it from a channel, with a context. That
// matters: a bare ReadString on stdin cannot be interrupted, so a Ctrl-C at an "allow? [y/N]" prompt
// would be swallowed and the program would sit there.
type terminal struct {
	lines chan string
	out   *printer
	echo  bool
}

func newTerminal(in io.Reader, out *printer, echo bool) *terminal {
	t := &terminal{lines: make(chan string), out: out, echo: echo}
	go func() {
		defer close(t.lines)
		sc := bufio.NewScanner(in)
		sc.Buffer(make([]byte, 64<<10), 1<<20)
		for sc.Scan() {
			t.lines <- sc.Text()
		}
	}()
	return t
}

// readLine waits for a line, or for ctx to end, or for the input to end (io.EOF).
func (t *terminal) readLine(ctx context.Context) (string, error) {
	select {
	case l, ok := <-t.lines:
		if !ok {
			return "", io.EOF
		}
		if t.echo {
			fmt.Fprintln(t.out, l)
		}
		return l, nil
	case <-ctx.Done():
		return "", context.Cause(ctx)
	}
}

// confirm is the agent's Confirm hook: show what is about to happen, and ask. Anything that is not a
// "y" is a no, and so is the end of the input.
func (t *terminal) confirm(ctx context.Context, r agent.ConfirmRequest) (bool, error) {
	t.out.header(r.Tool, r.What)
	if p := strings.TrimRight(r.Preview, "\n"); p != "" && p != r.What {
		fmt.Fprintln(t.out, p)
	}
	fmt.Fprint(t.out, "    allow? [y/N] ")
	l, err := t.readLine(ctx)
	if err == io.EOF {
		fmt.Fprintln(t.out)
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return strings.TrimSpace(l) == "y", nil
}

func isTerminal(f *os.File) bool {
	fi, err := f.Stat()
	return err == nil && fi.Mode()&os.ModeCharDevice != 0
}
