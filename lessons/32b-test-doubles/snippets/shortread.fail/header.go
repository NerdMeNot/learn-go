package header

import (
	"errors"
	"io"
)

// Magic reads the first 4 bytes of a file and checks they are "GOPK".
// Bug: one Read call is not promised to fill buf.
func Magic(r io.Reader) error {
	buf := make([]byte, 4)
	n, err := r.Read(buf)
	if err != nil {
		return err
	}
	if string(buf[:n]) != "GOPK" {
		return errors.New("not a GOPK file: starts " + string(buf[:n]))
	}
	return nil
}
