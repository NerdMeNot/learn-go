package main

import (
	"bytes"
	"fmt"

	"github.com/tdewolff/canvas"
	"github.com/tdewolff/canvas/renderers"
	"github.com/tdewolff/canvas/renderers/svg"
	"golang.org/x/image/font/gofont/goregular"
)

func main() {
	fonts := canvas.NewFontFamily("go")
	fonts.MustLoadFont(goregular.TTF, 0, canvas.FontRegular)

	// One small label. That's the whole drawing.
	c := canvas.New(40, 12)
	ctx := canvas.NewContext(c)
	ctx.DrawText(2, 4, canvas.NewTextLine(fonts.Face(12, canvas.Black), "Hello", canvas.Left))

	subset := svg.DefaultOptions
	subset.SubsetFonts = true

	noEmbed := svg.DefaultOptions
	noEmbed.EmbedFonts = false

	for _, w := range []struct {
		name   string
		writer canvas.Writer
	}{
		{"SVG, default options", renderers.SVG()},
		{"SVG, DefaultOptions + SubsetFonts", renderers.SVG(&subset)},
		{"SVG, DefaultOptions + no EmbedFonts", renderers.SVG(&noEmbed)},
		{"SVG, &svg.Options{SubsetFonts: true}", renderers.SVG(&svg.Options{SubsetFonts: true})},
		{"PDF, default options", renderers.PDF()},
	} {
		var buf bytes.Buffer
		if err := c.Write(&buf, w.writer); err != nil {
			panic(err)
		}
		fmt.Printf("%-38s %7d bytes", w.name, buf.Len())
		if _, rest, ok := bytes.Cut(buf.Bytes(), []byte(" width=")); ok {
			width, _, _ := bytes.Cut(rest, []byte(" "))
			fmt.Printf("   width=%s", width)
		}
		fmt.Println()
	}
}
