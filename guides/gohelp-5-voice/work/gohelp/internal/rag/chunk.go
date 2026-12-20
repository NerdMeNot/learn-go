package rag

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// Chunk is a piece of a document, the unit that gets searched and handed to the model.
type Chunk struct {
	ID      int
	Doc     string
	Title   string // the document's title
	Heading string // the nearest heading above it, if the chunker knows
	Text    string // single-spaced
}

func (c Chunk) Words() int { return len(strings.Fields(c.Text)) }

// Indexed is the text that is searched. With context on, the page title and heading go in front,
// so a chunk that says "this directive" also says which page and section it came from.
func (c Chunk) Indexed(context bool) string {
	if !context {
		return c.Text
	}
	head := c.Title
	if c.Heading != "" {
		head += " > " + c.Heading
	}
	return head + ": " + c.Text
}

// A Chunker cuts one document into chunks.
type Chunker struct {
	Name string
	Cut  func(d Doc) []Chunk
}

var headingLine = regexp.MustCompile(`(?m)^#{2,3} (.+?)(?: \{#[^}]*\})?\s*$`)

// section is a stretch of a document under one heading.
type section struct{ heading, text string }

func sections(d Doc) []section {
	idx := headingLine.FindAllStringSubmatchIndex(d.Text, -1)
	var out []section
	prev, heading := 0, ""
	for _, m := range idx {
		out = append(out, section{heading, d.Text[prev:m[0]]})
		prev, heading = m[1], d.Text[m[2]:m[3]]
	}
	return append(out, section{heading, d.Text[prev:]})
}

func newChunk(d Doc, heading, text string) Chunk {
	return Chunk{Doc: d.Name, Title: d.Title, Heading: heading, Text: Squash(text)}
}

// ParseChunker understands the names used on the command line:
//
//	w120      windows of 120 words, one after another
//	w120o30   the same, each window starting 90 words after the last (30 words shared)
//	p120      whole paragraphs, packed together up to about 120 words
//	sec       one chunk per section (the text under a heading)
//	doc       one chunk per document
func ParseChunker(name string) (Chunker, error) {
	num := func(s string) (int, error) { return strconv.Atoi(s) }
	switch {
	case name == "doc":
		return Chunker{name, func(d Doc) []Chunk { return []Chunk{newChunk(d, "", d.Text)} }}, nil
	case name == "sec":
		return Chunker{name, func(d Doc) []Chunk {
			var out []Chunk
			for _, s := range sections(d) {
				if c := newChunk(d, s.heading, s.text); c.Text != "" {
					out = append(out, c)
				}
			}
			return out
		}}, nil
	case strings.HasPrefix(name, "p"):
		n, err := num(name[1:])
		if err != nil {
			break
		}
		return Chunker{name, func(d Doc) []Chunk { return paragraphs(d, n) }}, nil
	case strings.HasPrefix(name, "w"):
		size, overlap := name[1:], "0"
		if i := strings.Index(size, "o"); i >= 0 {
			size, overlap = size[:i], size[i+1:]
		}
		n, err1 := num(size)
		o, err2 := num(overlap)
		if err1 != nil || err2 != nil || o >= n {
			break
		}
		return Chunker{name, func(d Doc) []Chunk { return windows(d, n, o) }}, nil
	}
	return Chunker{}, fmt.Errorf("unknown chunker %q (try w120, w120o30, p120, sec, doc)", name)
}

func windows(d Doc, n, overlap int) []Chunk {
	var out []Chunk
	// Windows run over the whole document, not section by section; the heading of a window
	// is the heading in force where it starts.
	type mark struct {
		word    int
		heading string
	}
	var marks []mark
	var all []string
	for _, s := range sections(d) {
		marks = append(marks, mark{len(all), s.heading})
		all = append(all, strings.Fields(s.text)...)
	}
	for start := 0; start < len(all); start += n - overlap {
		end := min(start+n, len(all))
		h := ""
		for _, m := range marks {
			if m.word <= start {
				h = m.heading
			}
		}
		out = append(out, newChunk(d, h, strings.Join(all[start:end], " ")))
		if end == len(all) {
			break
		}
	}
	return out
}

func paragraphs(d Doc, n int) []Chunk {
	var out []Chunk
	for _, s := range sections(d) {
		var cur []string
		size := 0
		flush := func() {
			if len(cur) > 0 {
				out = append(out, newChunk(d, s.heading, strings.Join(cur, "\n\n")))
				cur, size = nil, 0
			}
		}
		for _, p := range strings.Split(s.text, "\n\n") {
			w := len(strings.Fields(p))
			if w == 0 {
				continue
			}
			if size > 0 && size+w > n {
				flush()
			}
			cur, size = append(cur, p), size+w
		}
		flush()
	}
	return out
}

// CutAll chunks every document and numbers the chunks.
func (c Chunker) CutAll(docs []Doc) []Chunk {
	var all []Chunk
	for _, d := range docs {
		all = append(all, c.Cut(d)...)
	}
	for i := range all {
		all[i].ID = i
	}
	return all
}
