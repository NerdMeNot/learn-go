package main

import (
	"bytes"
	"fmt"
	"io"
	"math"
	"sort"
	"strings"

	"github.com/ledongthuc/pdf"

	"example.com/pdfs/sample"
)

func open(data []byte) pdf.Page {
	r, err := pdf.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		panic(err)
	}
	return r.Page(1)
}

// lines groups the page's text by its y position, top to bottom, and puts
// " | " between pieces that start at different x positions.
func lines(page pdf.Page) []string {
	byY := map[int][]pdf.Text{}
	var ys []int
	for _, t := range page.Content().Text {
		if t.S == "\uFFFD" { // see the styled text example
			continue
		}
		y := int(math.Round(t.Y))
		if _, ok := byY[y]; !ok {
			ys = append(ys, y)
		}
		byY[y] = append(byY[y], t)
	}
	sort.Sort(sort.Reverse(sort.IntSlice(ys)))

	var out []string
	for _, y := range ys {
		texts := byY[y]
		sort.SliceStable(texts, func(i, j int) bool { return texts[i].X < texts[j].X })
		var b strings.Builder
		for i, t := range texts {
			if i > 0 && t.X != texts[i-1].X {
				b.WriteString(" | ")
			}
			b.WriteString(t.S)
		}
		out = append(out, b.String())
	}
	return out
}

func main() {
	for _, c := range []struct {
		name string
		data []byte
	}{{"gopdf", sample.Invoice()}, {"fpdf", sample.InvoiceCore()}} {
		page := open(c.data)

		stream, err := io.ReadAll(page.V.Key("Contents").Reader())
		if err != nil {
			panic(err)
		}
		fmt.Printf("%s: the page moves text with Td: %v, TD: %v, Tm: %v\n", c.name,
			bytes.Contains(stream, []byte(" Td")), bytes.Contains(stream, []byte(" TD")), bytes.Contains(stream, []byte(" Tm")))

		rows, err := page.GetTextByRow()
		fmt.Printf("  GetTextByRow: %d row(s), error: %v\n", len(rows), err)
		for _, row := range rows {
			fmt.Printf("  row %d holds %d pieces of text\n", row.Position, len(row.Content))
		}
		cols, err := page.GetTextByColumn()
		fmt.Printf("  GetTextByColumn: %d column(s), error: %v\n", len(cols), err)
	}

	fmt.Println()
	texts := open(sample.Invoice()).Content().Text
	fmt.Println("the start of Content().Text (gopdf):")
	for _, t := range texts[:8] {
		fmt.Printf("  %q x=%.0f y=%.0f w=%.0f\n", t.S, t.X, t.Y, t.W)
	}

	fmt.Println()
	fmt.Println("grouped by hand from Content().Text (gopdf):")
	for _, line := range lines(open(sample.Invoice())) {
		fmt.Println(" ", line)
	}
}
