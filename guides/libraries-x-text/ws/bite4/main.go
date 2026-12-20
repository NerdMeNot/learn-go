// Encoders refuse what the charset lacks. Decoders never refuse anything.
package main

import (
	"fmt"

	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/charmap"
	"golang.org/x/text/encoding/japanese"
)

func main() {
	latin1 := charmap.ISO8859_1
	in := "café €5"

	out, err := latin1.NewEncoder().String(in)
	fmt.Printf("encode %q\n  plain            %q, %v\n", in, out, err)

	out, err = encoding.ReplaceUnsupported(latin1.NewEncoder()).String(in)
	fmt.Printf("  ReplaceUnsupported %q, %v\n", out, err)

	out, err = encoding.HTMLEscapeUnsupported(latin1.NewEncoder()).String(in)
	fmt.Printf("  HTMLEscapeUnsupported %q, %v\n", out, err)

	// A Windows-1252 file with the byte 0x81, which that table leaves undefined, and some bytes that are not Shift JIS at all.
	text, err := charmap.Windows1252.NewDecoder().String("caf\xe9 \x81")
	fmt.Printf("\ndecode \"caf\\xe9 \\x81\" as Windows-1252\n  %q, %v\n", text, err)
	text, err = japanese.ShiftJIS.NewDecoder().String("\xff\xfe")
	fmt.Printf("decode \"\\xff\\xfe\" as Shift JIS\n  %q, %v\n", text, err)
}
