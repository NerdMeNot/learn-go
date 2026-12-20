// Package notify tells customers things. This one writes to a file, which
// stands in for sending an email.
package notify

import (
	"context"
	"fmt"
	"os"
)

type File struct {
	path string
}

func New(path string) *File {
	return &File{path: path}
}

func (n *File) Notify(_ context.Context, id int, message string) error {
	f, err := os.OpenFile(n.path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = fmt.Fprintf(f, "to the customer on order %d: %s\n", id, message)
	return err
}
