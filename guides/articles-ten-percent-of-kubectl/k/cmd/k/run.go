package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"
	"time"
)

// env is everything the program touches in the outside world. A test passes its own.
type env struct {
	stdin  io.Reader
	stdout io.Writer
	stderr io.Writer
	getenv func(string) string
}

// run is the whole program: arguments in, exit code out.
//
//	0    it worked
//	1    it failed
//	2    you typed the command wrong
//	130  you pressed Ctrl-C (128 + signal 2, which is what shells use)
func run(ctx context.Context, args []string, e env) int {
	err := dispatch(ctx, args, e)
	var usage usageError
	switch {
	case err == nil:
		return 0
	case errors.As(err, &usage):
		fmt.Fprintln(e.stderr, "k:", usage.msg)
		return 2
	case errors.Is(err, context.Canceled):
		fmt.Fprintln(e.stderr, "k: interrupted")
		return 130
	default:
		fmt.Fprintln(e.stderr, "k:", err)
		return 1
	}
}

// A usageError means the user typed the command wrong, which is not
// the same thing as the command failing. Scripts can tell the two apart.
type usageError struct{ msg string }

func (e usageError) Error() string { return e.msg }

func usagef(format string, a ...any) error { return usageError{fmt.Sprintf(format, a...)} }

type command struct {
	name, summary string
	args          string // "<app>", or "" for none
	flags         []flagSpec
	examples      []string
	run           func(ctx context.Context, e env, o *options, args []string) error
}

func commands() []*command {
	return []*command{
		{
			name: "ls", summary: "list the pods", flags: []flagSpec{fNamespace, fKubeconfig, fTimeout, fOutput, fColor},
			examples: []string{"k ls", "k ls -o json", "k ls -n staging"}, run: runLs,
		},
		{
			name: "logs", summary: "print the logs of an app's pods", args: "<app>",
			flags:    []flagSpec{fFollow, fNamespace, fKubeconfig, fTimeout},
			examples: []string{"k logs api", "k logs -f api"}, run: runLogs,
		},
		{
			name: "restart", summary: "restart an app's deployment", args: "<app>",
			flags:    []flagSpec{fNamespace, fKubeconfig, fTimeout},
			examples: []string{"k restart api", "k restart -n staging api"}, run: runRestart,
		},
		{
			name: "config", summary: "show the settings k is using, and where each one came from",
			flags: []flagSpec{fNamespace, fKubeconfig, fTimeout}, examples: []string{"k config", "K_NAMESPACE=prod k config"}, run: runConfig,
		},
		{name: "completion", summary: "print a shell completion script", args: "bash", examples: []string{"source <(k completion bash)"}, run: runCompletion},
		{name: "version", summary: "print the version", run: runVersion},
	}
}

func find(name string) *command {
	for _, c := range commands() {
		if c.name == name {
			return c
		}
	}
	return nil
}

func dispatch(ctx context.Context, args []string, e env) error {
	if len(args) == 0 {
		return usagef("missing command (k help lists them)")
	}
	name, rest := args[0], args[1:]
	switch name {
	case "help", "-h", "--help":
		return help(e.stdout, rest)
	}
	cmd := find(name)
	if cmd == nil {
		msg := fmt.Sprintf("unknown command %q", name)
		if guess := suggest(name); guess != "" {
			msg += fmt.Sprintf(". Did you mean %q?", guess)
		}
		return usagef("%s (k help lists the commands)", msg)
	}

	var o options
	fs := flag.NewFlagSet(cmd.name, flag.ContinueOnError)
	fs.SetOutput(io.Discard) // we print our own errors, once
	for _, spec := range cmd.flags {
		spec.register(fs, &o)
	}
	if err := fs.Parse(rest); errors.Is(err, flag.ErrHelp) {
		return help(e.stdout, []string{name})
	} else if err != nil {
		return usagef("%v (k help %s shows the flags)", err, name)
	}

	positional := fs.Args()
	want := 0
	if cmd.args != "" {
		want = 1
	}
	if len(positional) != want {
		for _, a := range positional {
			if strings.HasPrefix(a, "-") {
				return usagef("flag %s has to come before the arguments, like: %s", a, cmd.examples[len(cmd.examples)-1])
			}
		}
		if want == 1 && len(positional) == 0 {
			return usagef("%s needs %s, like: %s", name, cmd.args, cmd.examples[len(cmd.examples)-1])
		}
		return usagef("%s takes %d argument(s), got %d", name, want, len(positional))
	}

	s, err := resolve(fs, e.getenv)
	if err != nil {
		return err
	}
	o.settings = s
	err = cmd.run(ctx, e, &o, positional)
	if errors.Is(err, context.DeadlineExceeded) {
		return fmt.Errorf("%s timed out after %s (raise it with --timeout)", name, s.timeout)
	}
	return err
}

// timeoutCtx gives a command that is supposed to finish a deadline for the whole thing.
func timeoutCtx(ctx context.Context, d time.Duration) (context.Context, context.CancelFunc) {
	return context.WithTimeout(ctx, d)
}

func help(w io.Writer, args []string) error {
	if len(args) == 0 {
		fmt.Fprintln(w, "k: the ten percent of kubectl I actually use\n\nusage: k <command> [flags] [arguments]\n\ncommands:")
		for _, c := range append(commands(), &command{name: "help", summary: "show help for a command"}) {
			fmt.Fprintf(w, "  %-11s %s\n", c.name, c.summary)
		}
		fmt.Fprintln(w, "\nexamples:\n  k ls\n  k logs -f api\n  k restart api\n\nflags go before arguments. 'k help <command>' lists a command's flags.")
		return nil
	}
	c := find(args[0])
	if c == nil {
		return usagef("no help for %q: that's not a command (k help lists them)", args[0])
	}
	usage := "k " + c.name
	if len(c.flags) > 0 {
		usage += " [flags]"
	}
	if c.args != "" {
		usage += " " + c.args
	}
	fmt.Fprintf(w, "usage: %s\n\n%s\n", usage, c.summary)
	if len(c.flags) > 0 {
		fmt.Fprintln(w, "\nflags:")
		for _, f := range c.flags {
			fmt.Fprintln(w, "  "+f.help())
		}
	}
	if len(c.examples) > 0 {
		fmt.Fprintln(w, "\nexamples:")
		for _, ex := range c.examples {
			fmt.Fprintln(w, "  "+ex)
		}
	}
	return nil
}

// suggest returns the command whose name is closest to what was typed, if any is close.
func suggest(typed string) string {
	best, bestDist := "", 3 // more than two typos away isn't a guess, it's noise
	for _, c := range commands() {
		if d := distance(typed, c.name); d < bestDist {
			best, bestDist = c.name, d
		}
	}
	return best
}

// distance is the number of edits between a and b, where an edit is adding, removing
// or changing a letter, or swapping two neighbours (the commonest typo).
func distance(a, b string) int {
	rows := make([][]int, len(a)+1)
	for i := range rows {
		rows[i] = make([]int, len(b)+1)
		rows[i][0] = i
	}
	for j := range rows[0] {
		rows[0][j] = j
	}
	for i := 1; i <= len(a); i++ {
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			rows[i][j] = min(rows[i-1][j]+1, rows[i][j-1]+1, rows[i-1][j-1]+cost)
			if i > 1 && j > 1 && a[i-1] == b[j-2] && a[i-2] == b[j-1] {
				rows[i][j] = min(rows[i][j], rows[i-2][j-2]+1)
			}
		}
	}
	return rows[len(a)][len(b)]
}
