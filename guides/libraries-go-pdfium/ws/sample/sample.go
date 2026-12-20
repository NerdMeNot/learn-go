// Package sample builds a small two-page PDF by hand, so every program on the
// page reads the same file and no PDF has to be downloaded.
package sample

import (
	"bytes"
	"fmt"
)

// Invoice returns a two-page PDF. Page 1 is an invoice with a black rule
// under the title, page 2 holds the terms.
func Invoice() []byte {
	page1 := "BT /F1 28 Tf 72 760 Td (Invoice 1042) Tj ET\n" +
		"0 g 72 740 451 8 re f\n" +
		"BT /F1 14 Tf 72 700 Td (Desk lamp) Tj ET BT /F1 14 Tf 440 700 Td (24.50) Tj ET\n" +
		"BT /F1 14 Tf 72 680 Td (Cable ties) Tj ET BT /F1 14 Tf 440 680 Td (21.25) Tj ET\n" +
		"BT /F1 14 Tf 72 660 Td (Total) Tj ET BT /F1 14 Tf 440 660 Td (45.75) Tj ET\n"
	page2 := "BT /F1 14 Tf 72 760 Td (Terms: pay within 30 days.) Tj ET\n"

	objects := []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R 5 0 R] /Count 2 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 595 842] /Contents 4 0 R /Resources << /Font << /F1 7 0 R >> >> >>",
		stream(page1),
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 595 842] /Contents 6 0 R /Resources << /Font << /F1 7 0 R >> >> >>",
		stream(page2),
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>",
	}

	var buf bytes.Buffer
	buf.WriteString("%PDF-1.4\n")
	offsets := make([]int, len(objects))
	for i, body := range objects {
		offsets[i] = buf.Len()
		fmt.Fprintf(&buf, "%d 0 obj\n%s\nendobj\n", i+1, body)
	}
	xref := buf.Len()
	fmt.Fprintf(&buf, "xref\n0 %d\n0000000000 65535 f \n", len(objects)+1)
	for _, off := range offsets {
		fmt.Fprintf(&buf, "%010d 00000 n \n", off)
	}
	fmt.Fprintf(&buf, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(objects)+1, xref)
	return buf.Bytes()
}

func stream(content string) string {
	return fmt.Sprintf("<< /Length %d >>\nstream\n%sendstream", len(content), content)
}
