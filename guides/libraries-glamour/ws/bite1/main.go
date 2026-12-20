// Command bite1 renders one line of Markdown and shows what Glamour hands
// back, and what lipgloss.Fprint writes to something that is not a terminal.
package main

import (
	"bytes"
	"fmt"
	"strings"

	"charm.land/glamour/v2"
	"charm.land/lipgloss/v2"
)

func main() {
	out, err := glamour.Render("**done** in `3s`", "dark")
	if err != nil {
		panic(err)
	}
	fmt.Printf("glamour.Render: %d bytes, %d escape codes\n", len(out), strings.Count(out, "\x1b"))

	// A bytes.Buffer is not a terminal, which is what a pipe or a file looks like.
	var buf bytes.Buffer
	if _, err := lipgloss.Fprint(&buf, out); err != nil {
		panic(err)
	}
	fmt.Printf("lipgloss.Fprint to a buffer: %d bytes, %d escape codes\n", buf.Len(), strings.Count(buf.String(), "\x1b"))
	fmt.Printf("%q\n", strings.TrimSpace(buf.String()))
}
