// Package readback reads a generated PDF back with ledongthuc/pdf, so the
// pages in this guide can be shown as text and positions.
package readback

import (
	"bytes"
	"fmt"

	"github.com/ledongthuc/pdf"
)

const ptPerMM = 72 / 25.4

// Line is a piece of text on a page. X is the distance from the left edge and
// Y the distance from the top edge, both in millimetres.
type Line struct {
	Page int
	X, Y float64
	Text string
}

// Pages returns how many pages the PDF has.
func Pages(b []byte) (int, error) {
	r, err := pdf.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		return 0, err
	}
	return r.NumPage(), nil
}

// Lines returns every piece of text in the PDF, with its place on the page.
func Lines(b []byte) ([]Line, error) {
	r, err := pdf.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		return nil, err
	}
	// Every page of a maroto document has the size written on the page tree.
	height := r.Trailer().Key("Root").Key("Pages").Key("MediaBox").Index(3).Float64()
	var out []Line
	for n := 1; n <= r.NumPage(); n++ {
		for _, t := range r.Page(n).Content().Text {
			// The reader hands back one glyph at a time. Glyphs that
			// start at the same point belong to the same string.
			l := Line{n, t.X / ptPerMM, (height - t.Y) / ptPerMM, t.S}
			if last := len(out) - 1; last >= 0 && out[last].Page == n && out[last].X == l.X && out[last].Y == l.Y {
				out[last].Text += l.Text
				continue
			}
			out = append(out, l)
		}
	}
	return out, nil
}

// Print writes the lines in a form the guide shows.
func Print(lines []Line) {
	for _, l := range lines {
		fmt.Printf("page %d  x=%5.1f  y=%5.1f  %q\n", l.Page, l.X, l.Y, l.Text)
	}
}
