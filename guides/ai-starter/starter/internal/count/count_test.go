package count

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReader(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want Stats
	}{
		{"empty", "", Stats{}},
		{"one line, no newline", "hello world", Stats{Lines: 1, Words: 2, Bytes: 11}},
		{"two lines", "a b\nc\n", Stats{Lines: 2, Words: 3, Bytes: 6}},
		{"runs of spaces and tabs", "a  \t b\n", Stats{Lines: 1, Words: 2, Bytes: 7}},
		{"bytes, not characters", "héllo\n", Stats{Lines: 1, Words: 1, Bytes: 7}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Reader(strings.NewReader(tt.in))
			if err != nil {
				t.Fatalf("Reader(%q) error: %v", tt.in, err)
			}
			if got != tt.want {
				t.Errorf("Reader(%q) = %+v, want %+v", tt.in, got, tt.want)
			}
		})
	}
}

// writeFiles makes n files of two lines and four words each, and returns their paths.
func writeFiles(t *testing.T, n int) []string {
	t.Helper()
	dir := t.TempDir()
	var paths []string
	for i := range n {
		path := filepath.Join(dir, fmt.Sprintf("f%d.txt", i))
		if err := os.WriteFile(path, []byte("one two\nthree four\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		paths = append(paths, path)
	}
	return paths
}

func TestFiles(t *testing.T) {
	got, err := Files(writeFiles(t, 8))
	if err != nil {
		t.Fatal(err)
	}
	want := Stats{Lines: 16, Words: 32, Bytes: 8 * 19}
	if got != want {
		t.Errorf("Files = %+v, want %+v", got, want)
	}
}

func TestFilesMissing(t *testing.T) {
	paths := append(writeFiles(t, 1), filepath.Join(t.TempDir(), "nope.txt"))
	got, err := Files(paths)
	if !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("error = %v, want one wrapping fs.ErrNotExist", err)
	}
	if want := (Stats{Lines: 2, Words: 4, Bytes: 19}); got != want {
		t.Errorf("Files = %+v, want %+v (the readable file still counts)", got, want)
	}
}
