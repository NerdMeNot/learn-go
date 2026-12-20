package main

import (
	"fmt"
	"io"
	"strings"
	"sync"

	"gohelp/internal/agent"
)

// printer is stdout, remembering whether the cursor is at the start of a line, so that tool
// activity can start on a fresh line without leaving blank ones behind.
type printer struct {
	mu         sync.Mutex // gohelp talk prints from two goroutines: the one that listens and the one that speaks
	w          io.Writer
	bol        bool
	headerDone bool // the "> tool what" line of the current tool call has been printed already
}

func newPrinter(w io.Writer) *printer { return &printer{w: w, bol: true} }

func (p *printer) Write(b []byte) (int, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if len(b) > 0 {
		p.bol = b[len(b)-1] == '\n'
	}
	return p.w.Write(b)
}

func (p *printer) ensureNewline() {
	p.mu.Lock()
	mid := !p.bol
	p.mu.Unlock()
	if mid {
		fmt.Fprintln(p)
	}
}

// header prints "> tool what" once per call.
func (p *printer) header(tool, what string) {
	if p.headerDone {
		return
	}
	p.ensureNewline()
	fmt.Fprintf(p, "> %s %s\n", tool, what)
	p.headerDone = true
}

// hooks shows tool calls as they happen.
func (p *printer) hooks() agent.Hooks {
	return agent.Hooks{
		OnToolStart: func(name, what string) { p.header(name, what) },
		OnToolEnd: func(name, out string, err error, denied bool) {
			p.header(name, "")
			p.headerDone = false
			switch {
			case denied:
				fmt.Fprintln(p, "    (the user said no)")
			case err != nil:
				if out = strings.TrimRight(out, "\n"); out != "" {
					p.show(out)
				}
				fmt.Fprintln(p, "    error:", err)
			default:
				p.show(strings.TrimRight(out, "\n"))
			}
		},
	}
}

// show prints a tool's output, indented, unless there is a lot of it.
func (p *printer) show(out string) {
	if out == "" {
		return
	}
	lines := strings.Split(out, "\n")
	if len(lines) > 12 {
		fmt.Fprintf(p, "    (%d lines)\n", len(lines))
		return
	}
	for _, l := range lines {
		fmt.Fprintln(p, "   ", l)
	}
}
