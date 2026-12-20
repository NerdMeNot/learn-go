package main

import (
	"fmt"
	"strings"

	"github.com/sahilm/fuzzy"
)

// highlight wraps each run of matched characters in [ ]. MatchedIndexes are
// byte offsets into the string, so we walk it with range, which gives byte
// offsets too.
func highlight(s string, indexes []int) string {
	matched := make(map[int]bool, len(indexes))
	for _, i := range indexes {
		matched[i] = true
	}
	var b strings.Builder
	open := false
	for i, r := range s {
		if matched[i] && !open {
			b.WriteByte('[')
			open = true
		} else if !matched[i] && open {
			b.WriteByte(']')
			open = false
		}
		b.WriteRune(r)
	}
	if open {
		b.WriteByte(']')
	}
	return b.String()
}

type command struct {
	name string
	keys string
}

// commands is a fuzzy.Source: Find needs a []string, FindFrom needs these two methods.
type commands []command

func (c commands) String(i int) string { return c[i].name }
func (c commands) Len() int            { return len(c) }

func main() {
	files := []string{
		"cmd/server/main.go",
		"internal/handlers/user_handler.go",
		"internal/handlers/user_handler_test.go",
		"internal/models/UserHistory.go",
		"docs/how-to-run.md",
		"README.md",
		"Makefile",
	}
	for _, pattern := range []string{"uh", "main", "htr"} {
		fmt.Printf("%q\n", pattern)
		for _, m := range fuzzy.Find(pattern, files) {
			fmt.Printf("  %4d  %s\n", m.Score, highlight(m.Str, m.MatchedIndexes))
		}
	}

	palette := commands{
		{"Open File", "Ctrl+P"},
		{"Open Folder", "Ctrl+K Ctrl+O"},
		{"Toggle Word Wrap", "Alt+Z"},
		{"Format Document", "Shift+Alt+F"},
		{"Go to Line", "Ctrl+G"},
	}
	fmt.Println()
	for _, pattern := range []string{"ofo", "tww", "gtl"} {
		fmt.Printf("%q\n", pattern)
		for _, m := range fuzzy.FindFrom(pattern, palette) {
			fmt.Printf("  %-22s %s\n", highlight(m.Str, m.MatchedIndexes), palette[m.Index].keys)
		}
	}
}
