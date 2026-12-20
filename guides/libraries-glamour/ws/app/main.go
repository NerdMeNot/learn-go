// Command app prints a changelog, written as Markdown, in the terminal.
package main

import (
	"fmt"
	"os"

	"charm.land/glamour/v2"
	"charm.land/lipgloss/v2"
)

const changelog = `# deploy v0.4

Two things changed, and one of them might surprise you.

## What's new

- **dry runs**: ` + "`deploy --dry-run`" + ` shows the plan and touches nothing
- *quieter logs*: only warnings and errors by default
- a ` + "`-q`" + ` flag, if even that is too much

## Config

Put this in ` + "`deploy.toml`" + `:

` + "```toml" + `
region = "eu-west"
retries = 3
` + "```" + `

Full notes are on [the releases page](https://example.com/releases).
`

func main() {
	r, err := glamour.NewTermRenderer(
		glamour.WithStylePath("dark"),
		glamour.WithWordWrap(60),
	)
	if err != nil {
		fmt.Fprintln(os.Stderr, "renderer:", err)
		os.Exit(1)
	}
	out, err := r.Render(changelog)
	if err != nil {
		fmt.Fprintln(os.Stderr, "render:", err)
		os.Exit(1)
	}
	lipgloss.Print(out)
}
