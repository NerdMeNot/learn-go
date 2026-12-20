package main

import (
	"context"
	"flag"
	"fmt"
	"slices"
	"strings"
	"time"

	"gohelp/internal/caller"
	"gohelp/internal/line"
	"gohelp/internal/phone"
	"gohelp/internal/voice"
)

// callCmd rings gohelp with a recorded caller and says what the call was like. It is the voice seam with a
// phone line in front of it: there is no microphone and no speaker, only a script of recordings going in and a
// listener counting what comes out.
//
//	$ gohelp call interrupt
//	$ gohelp call -agent naive ask
//
// -agent picks which version of the answering loop picks up (see internal/phone); the default is the one
// gohelp ships. The model is whatever ANTHROPIC_BASE_URL points at: against fakeclaude, it is the script.
func callCmd(ctx context.Context, args []string, e env) int {
	fs := flag.NewFlagSet("call", flag.ContinueOnError)
	fs.SetOutput(e.err)
	var o options
	o.register(fs)
	name := fs.String("agent", "final", "which version of the loop answers: "+strings.Join(agentNames(), ", "))
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() != 1 || !slices.Contains(caller.Scripts, fs.Arg(0)) {
		fmt.Fprintf(e.err, "usage: gohelp call [-agent NAME] %s\n", strings.Join(caller.Scripts, "|"))
		return 2
	}
	answer, ok := phone.Agents[*name]
	if !ok {
		fmt.Fprintf(e.err, "gohelp: no agent %q (have: %s)\n", *name, strings.Join(agentNames(), ", "))
		return 2
	}
	o.noTools = true // nobody can say yes to a prompt out loud
	out, stderr := newPrinter(e.out), newPrinter(e.err)
	a, err := build(ctx, e, &o, out, newTerminal(strings.NewReader(""), out, false), stderr)
	if err != nil {
		fmt.Fprintln(stderr, "gohelp:", err)
		return 1
	}
	defer a.close()

	resp := voice.NewResponder(a.session)
	defer resp.Close()

	callerEnd, agentEnd := line.New()
	c := caller.Start(callerEnd)
	actx, hangUp := context.WithCancel(ctx)
	agentDone := make(chan struct{})
	go func() {
		defer close(agentDone)
		answer(actx, phone.Deps{Line: agentEnd, Session: a.session, Resp: resp, Mark: c.Mark})
	}()

	err = caller.Call(fs.Arg(0), c, out)
	callerEnd.Close() // hang up
	select {
	case <-agentDone:
	case <-time.After(3 * time.Second):
	}
	hangUp()
	<-agentDone
	if err != nil {
		fmt.Fprintln(stderr, "gohelp:", err)
		return 1
	}
	return 0
}

func agentNames() []string {
	var names []string
	for n := range phone.Agents {
		names = append(names, n)
	}
	slices.Sort(names)
	return names
}
