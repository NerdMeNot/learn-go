// Package payments is a stand-in for a payments provider. Instead of moving
// money it writes a line to a file, so we can see what would have been paid.
package payments

import (
	"context"
	"fmt"
	"os"
)

type Stub struct {
	path string
}

func New(path string) *Stub {
	return &Stub{path: path}
}

func (s *Stub) Pay(_ context.Context, id, amount int) error {
	f, err := os.OpenFile(s.path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = fmt.Fprintf(f, "order %d: paid $%d\n", id, amount)
	return err
}
