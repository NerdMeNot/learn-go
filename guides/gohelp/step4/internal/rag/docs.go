// Package rag is the whole pipeline except the embedding model: documents, chunking, keyword and vector
// search, fusing two result lists, storing an index, measuring how good the answers are, and the
// search_docs tool that hands all of it to the agent.
//
// It descends from the ai-rag page's rag package, with the changes a program that runs for more than one
// question needs: every call that can wait takes a context, errors are returned (the original panics inside
// Search), the embedding cache is keyed by model as well as text, and an index remembers which model built
// it and refuses to be searched with another.
package rag

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// Doc is one page of documentation.
type Doc struct {
	Name  string // file name, e.g. "layout.md"
	Title string
	Text  string
}

var (
	frontComment = regexp.MustCompile(`(?s)\A<!--\{.*?\}-->\s*`)
	frontYAML    = regexp.MustCompile(`(?s)\A---\n.*?\n---\n`)
	titleLine    = regexp.MustCompile(`(?m)"?[Tt]itle"?:\s*"([^"]+)"`)
)

// LoadDocs reads every .md file in dir, in name order. The front matter (the block at the top
// that the Go website uses for its own page layout) is cut off, and its title kept.
func LoadDocs(dir string) ([]Doc, error) {
	paths, err := filepath.Glob(filepath.Join(dir, "*.md"))
	if err != nil {
		return nil, err
	}
	if len(paths) == 0 {
		return nil, fmt.Errorf("no .md files in %s", dir)
	}
	sort.Strings(paths)
	var docs []Doc
	for _, p := range paths {
		b, err := os.ReadFile(p)
		if err != nil {
			return nil, err
		}
		text := string(b)
		d := Doc{Name: filepath.Base(p)}
		for _, fm := range []*regexp.Regexp{frontComment, frontYAML} {
			if loc := fm.FindStringIndex(text); loc != nil {
				if m := titleLine.FindStringSubmatch(text[:loc[1]]); m != nil {
					d.Title = m[1]
				}
				text = text[loc[1]:]
			}
		}
		d.Text = text
		docs = append(docs, d)
	}
	return docs, nil
}

// Squash turns every run of whitespace into one space. Chunks are compared with answers this way.
func Squash(s string) string { return strings.Join(strings.Fields(s), " ") }
