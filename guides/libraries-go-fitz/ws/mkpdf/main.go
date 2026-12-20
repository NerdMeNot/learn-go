// Command mkpdf writes two small PDFs to play with: sample.pdf, a two-page
// invoice made of text, and scan.pdf, one page that is only a picture.
package main

import (
	"bytes"
	"fmt"
	"log"
	"os"
)

// file collects numbered PDF objects and writes them out with the offset table.
type file struct {
	buf     bytes.Buffer
	offsets []int
}

func (f *file) add(dict string, stream []byte) {
	f.offsets = append(f.offsets, f.buf.Len())
	fmt.Fprintf(&f.buf, "%d 0 obj\n", len(f.offsets))
	if stream == nil {
		fmt.Fprintf(&f.buf, "<< %s >>\nendobj\n", dict)
		return
	}
	fmt.Fprintf(&f.buf, "<< %s /Length %d >>\nstream\n", dict, len(stream))
	f.buf.Write(stream)
	f.buf.WriteString("\nendstream\nendobj\n")
}

func (f *file) save(name string) error {
	start := f.buf.Len()
	fmt.Fprintf(&f.buf, "xref\n0 %d\n0000000000 65535 f \n", len(f.offsets)+1)
	for _, off := range f.offsets {
		fmt.Fprintf(&f.buf, "%010d 00000 n \n", off)
	}
	fmt.Fprintf(&f.buf, "trailer\n<< /Size %d /Root 1 0 R /Info 4 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(f.offsets)+1, start)
	return os.WriteFile(name, f.buf.Bytes(), 0o644)
}

// newFile starts a file with the objects every document has: 1 catalog,
// 2 page list, 3 font, 4 info. Pages are objects 5, 6, 7, ... in pairs
// (page, contents), so page i is object 5+2i.
func newFile(title string, pages int) *file {
	f := &file{}
	f.buf.WriteString("%PDF-1.4\n")
	f.add("/Type /Catalog /Pages 2 0 R", nil)
	kids := ""
	for i := 0; i < pages; i++ {
		kids += fmt.Sprintf("%d 0 R ", 5+2*i)
	}
	f.add(fmt.Sprintf("/Type /Pages /Count %d /Kids [%s]", pages, kids), nil)
	f.add("/Type /Font /Subtype /Type1 /BaseFont /Helvetica", nil)
	f.add(fmt.Sprintf("/Title (%s) /Author (Learn Go)", title), nil)
	return f
}

func main() {
	// sample.pdf: two pages of text.
	invoice := [][]string{
		{"Invoice 2027-014", "Desk lamp   1 x 24.50", "Notebook   3 x 7.25", "Total 46.25"},
		{"Terms: pay within 30 days.", "Thank you!"},
	}
	f := newFile("Invoice 2027-014", len(invoice))
	for _, lines := range invoice {
		var s bytes.Buffer
		for i, line := range lines {
			fmt.Fprintf(&s, "BT /F1 14 Tf 72 %d Td (%s) Tj ET\n", 760-30*i, line)
		}
		f.add("/Type /Page /Parent 2 0 R /MediaBox [0 0 595 842] /Resources << /Font << /F1 3 0 R >> >> /Contents "+fmt.Sprint(len(f.offsets)+2)+" 0 R", nil)
		f.add("", s.Bytes())
	}
	if err := f.save("sample.pdf"); err != nil {
		log.Fatal(err)
	}

	// scan.pdf: one page that is a picture of stripes, with no text in it.
	pixels := make([]byte, 64*64)
	for i := range pixels {
		pixels[i] = byte(255 * (((i%64)/8 + (i/64)/8) % 2))
	}
	g := newFile("A scan", 1)
	g.add("/Type /Page /Parent 2 0 R /MediaBox [0 0 595 842] /Resources << /XObject << /Im1 7 0 R >> >> /Contents 6 0 R", nil)
	g.add("", []byte("q 400 0 0 400 100 200 cm /Im1 Do Q"))
	g.add("/Type /XObject /Subtype /Image /Width 64 /Height 64 /ColorSpace /DeviceGray /BitsPerComponent 8", pixels)
	if err := g.save("scan.pdf"); err != nil {
		log.Fatal(err)
	}
}
