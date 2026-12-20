package main

import (
	"context"
	"fmt"
	"os"
	"runtime/debug"
	"strings"
)

// useColor decides whether to colour the output: when asked to, or when auto and a
// person is probably looking at a terminal. NO_COLOR is a convention, see no-color.org.
func useColor(mode string, e env) bool {
	switch mode {
	case "always":
		return true
	case "never":
		return false
	}
	if e.getenv("NO_COLOR") != "" || e.getenv("TERM") == "dumb" {
		return false
	}
	f, ok := e.stdout.(*os.File)
	if !ok {
		return false
	}
	info, err := f.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

// version is filled in by the build: go build -ldflags "-X main.version=v0.3.0".
var version = ""

func runVersion(ctx context.Context, e env, o *options, _ []string) error {
	v := version
	info, ok := debug.ReadBuildInfo()
	if v == "" && ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
		v = info.Main.Version // set when installed with: go install example.com/k@v0.3.0
	}
	if v == "" {
		v = "dev"
	}
	line := "k " + v
	if ok {
		line += " (" + info.GoVersion + ")"
	}
	_, err := fmt.Fprintln(e.stdout, line)
	return err
}

func runCompletion(ctx context.Context, e env, o *options, args []string) error {
	if args[0] != "bash" {
		return usagef("no completion for %q yet: only bash", args[0])
	}
	var b strings.Builder
	var names []string
	for _, c := range commands() {
		names = append(names, c.name)
	}
	names = append(names, "help")
	fmt.Fprintf(&b, "_k() {\n\tlocal cur=${COMP_WORDS[COMP_CWORD]} prev=${COMP_WORDS[COMP_CWORD-1]}\n")
	fmt.Fprintf(&b, "\tif [ \"$COMP_CWORD\" -eq 1 ]; then\n\t\tCOMPREPLY=($(compgen -W %q -- \"$cur\"))\n\t\treturn\n\tfi\n", strings.Join(names, " "))
	fmt.Fprintf(&b, "\tcase \"$prev\" in\n\t\t-o|--output) COMPREPLY=($(compgen -W \"text json\" -- \"$cur\")); return ;;\n")
	fmt.Fprintf(&b, "\t\t--color) COMPREPLY=($(compgen -W \"auto always never\" -- \"$cur\")); return ;;\n\tesac\n")
	fmt.Fprintf(&b, "\tcase \"${COMP_WORDS[1]}\" in\n")
	for _, c := range commands() {
		var words []string
		for _, f := range c.flags {
			words = append(words, "--"+f.long)
			if f.short != "" {
				words = append(words, "-"+f.short)
			}
		}
		if len(words) > 0 {
			fmt.Fprintf(&b, "\t\t%s) COMPREPLY=($(compgen -W %q -- \"$cur\")) ;;\n", c.name, strings.Join(words, " "))
		}
	}
	fmt.Fprintf(&b, "\tesac\n}\ncomplete -F _k k\n")
	_, err := fmt.Fprint(e.stdout, b.String())
	return err
}
