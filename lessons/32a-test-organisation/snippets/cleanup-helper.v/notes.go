package notes

import (
	"fmt"
	"io"
)

// Add writes one note on its own line.
func Add(w io.Writer, note string) error {
	_, err := fmt.Fprintln(w, note)
	return err
}
