package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"strings"

	"gohelp/internal/claude"
	"gohelp/internal/voice"
)

// talkCmd is the voice seam with a keyboard instead of a microphone and a terminal instead of a speaker.
// Every line of input is something the person said; the answer is printed as the model writes it, as a speaker
// would say it; and a new line while an answer is still coming is the person talking over it: the answer is
// stopped, and the new question is asked. Nothing here knows about audio. A real voice pipeline replaces the
// line reader with speech-to-text and the printing with text-to-speech, and keeps everything else.
//
//	$ gohelp talk
//	heard: what is a goroutine?
//	say: A goroutine is a function running concurrently with [interrupted]
//	heard: no wait, what is a channel?
//	say: A channel is ...
func talkCmd(ctx context.Context, args []string, e env) int {
	fs := flag.NewFlagSet("talk", flag.ContinueOnError)
	fs.SetOutput(e.err)
	var o options
	o.register(fs)
	withTools := fs.Bool("with-tools", false, "also give the assistant its file and shell tools (nobody can say yes to a prompt out loud, so edits and commands are refused)")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	o.noTools = !*withTools
	out, stderr := newPrinter(e.out), newPrinter(e.err)
	// A prompt cannot be answered while talking: an empty input means every confirmation is a no.
	term := newTerminal(strings.NewReader(""), out, false)
	a, err := build(ctx, e, &o, out, term, stderr)
	if err != nil {
		fmt.Fprintln(stderr, "gohelp:", err)
		return 1
	}
	defer a.close()

	resp := voice.NewResponder(a.session)
	defer resp.Close()

	lines := make(chan string)
	go func() {
		defer close(lines)
		sc := bufio.NewScanner(e.in)
		sc.Buffer(make([]byte, 64<<10), 1<<20)
		for sc.Scan() {
			select {
			case lines <- sc.Text():
			case <-ctx.Done():
				return
			}
		}
	}()

	var last *voice.Turn
	for {
		select {
		case <-e.interrupts:
			resp.Close()
			out.ensureNewline()
			fmt.Fprintln(stderr, "stopped by Ctrl-C.")
			return 130
		case <-ctx.Done():
			return 130
		case line, ok := <-lines:
			if !ok { // the person stopped talking: let the last answer finish
				if last != nil {
					last.Wait()
				}
				out.ensureNewline()
				fmt.Fprintf(stderr, "tokens: %s\n", claude.Summary(a.model, a.session.Usage()))
				return 0
			}
			line = strings.TrimSpace(line)
			if line == "" {
				continue
			}
			resp.Interrupt() // the person is talking: stop the speaker first, then note what was said
			out.ensureNewline()
			fmt.Fprintf(out, "heard: %s\n", line)
			last, err = resp.Ask(ctx, line, speaker(out, stderr))
			if err != nil {
				fmt.Fprintln(stderr, "gohelp:", err)
				return 1
			}
		}
	}
}

// speaker is the part a text-to-speech engine would be: it takes the answer in pieces.
func speaker(out, stderr *printer) voice.Handler {
	started := false
	return voice.Handler{
		OnDelta: func(d string) {
			if !started {
				started = true
				out.ensureNewline()
				fmt.Fprint(out, "say: ")
			}
			fmt.Fprint(out, d)
		},
		OnDone: func(text string, err error) {
			switch {
			case err == nil:
			case errors.Is(err, context.Canceled):
				if started {
					fmt.Fprint(out, "[interrupted]")
				}
			default:
				out.ensureNewline()
				fmt.Fprintln(stderr, "gohelp:", err)
			}
			out.ensureNewline()
		},
	}
}
