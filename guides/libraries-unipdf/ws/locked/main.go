package main

import (
	"bytes"
	"fmt"

	"github.com/unidoc/unipdf/v5/creator"
	"github.com/unidoc/unipdf/v5/extractor"
	"github.com/unidoc/unipdf/v5/model"
)

// tiny builds a one-page PDF by hand, with a correct cross-reference table.
func tiny(text string) []byte {
	var b bytes.Buffer
	var offs []int
	obj := func(s string) {
		offs = append(offs, b.Len())
		fmt.Fprintf(&b, "%d 0 obj\n%s\nendobj\n", len(offs), s)
	}
	b.WriteString("%PDF-1.4\n")
	obj("<< /Type /Catalog /Pages 2 0 R >>")
	obj("<< /Type /Pages /Kids [3 0 R] /Count 1 >>")
	obj("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 300 100] /Contents 4 0 R /Resources << /Font << /F1 5 0 R >> >> >>")
	stream := fmt.Sprintf("BT /F1 18 Tf 20 50 Td (%s) Tj ET", text)
	obj(fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(stream), stream))
	obj("<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>")
	xref := b.Len()
	fmt.Fprintf(&b, "xref\n0 %d\n0000000000 65535 f \n", len(offs)+1)
	for _, o := range offs {
		fmt.Fprintf(&b, "%010d 00000 n \n", o)
	}
	fmt.Fprintf(&b, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(offs)+1, xref)
	return b.Bytes()
}

func main() {
	// Reading a PDF: open it, count pages, fetch page 1.
	r, err := model.NewPdfReader(bytes.NewReader(tiny("Invoice 1042: total 45.75")))
	fmt.Println("open:", err)
	n, _ := r.GetNumPages()
	fmt.Println("pages:", n)
	page, err := r.GetPage(1)
	fmt.Println("page 1:", err)

	// Reading the text on it.
	ex, _ := extractor.New(page)
	text, err := ex.ExtractText()
	fmt.Printf("text: %q, err: %v\n", text, err)

	// Writing a PDF, and not looking at the error.
	c := creator.New()
	c.NewPage()
	p := c.NewStyledParagraph()
	p.Append("hello")
	c.Draw(p)
	var buf bytes.Buffer
	c.Write(&buf)
	fmt.Println("bytes written:", buf.Len())
}
