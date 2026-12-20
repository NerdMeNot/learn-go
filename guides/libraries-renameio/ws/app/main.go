package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/google/renameio/v2"
)

const before = "theme=dark\nfont=mono\nsize=12\nlang=en\n"

var errCrash = errors.New("the network dropped")

// produce writes a new config, but only gets halfway before failing.
func produce(w io.Writer) error {
	if _, err := io.WriteString(w, "theme=light\nfont=serif\n"); err != nil {
		return err
	}
	return errCrash
}

// saveByHand is the obvious way: create the file, write into it.
func saveByHand(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return produce(f)
}

// saveAtomically writes into a pending file and swaps it in at the end.
func saveAtomically(path string) error {
	t, err := renameio.NewPendingFile(path)
	if err != nil {
		return err
	}
	defer t.Cleanup()
	if err := produce(t); err != nil {
		return err
	}
	return t.CloseAtomicallyReplace()
}

func main() {
	dir, err := os.MkdirTemp("", "app")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "settings.conf")

	for _, save := range []struct {
		name string
		fn   func(string) error
	}{
		{"os.Create and write", saveByHand},
		{"renameio", saveAtomically},
	} {
		if err := os.WriteFile(path, []byte(before), 0o644); err != nil {
			panic(err)
		}
		err := save.fn(path)
		got, _ := os.ReadFile(path)
		entries, _ := os.ReadDir(dir)
		fmt.Printf("%s\n  save returned: %v\n  file now:      %q\n  folder holds:  %d file(s)\n\n", save.name, err, got, len(entries))
	}
}
