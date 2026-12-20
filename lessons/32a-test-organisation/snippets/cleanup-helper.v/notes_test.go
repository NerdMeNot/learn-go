package notes

import (
	"os"
	"path/filepath"
	"testing"
)

// newFile is a helper: it hands the test an open file and closes it afterwards.
func newFile(t *testing.T) *os.File {
	t.Helper()
	f, err := os.Create(filepath.Join(t.TempDir(), "notes.txt"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		f.Close()
		t.Log("cleanup: registered second, by the helper")
	})
	return f
}

func TestAdd(t *testing.T) {
	t.Cleanup(func() { t.Log("cleanup: registered first, by the test") })
	f := newFile(t)
	if err := Add(f, "milk"); err != nil {
		t.Fatal(err)
	}
	t.Log("test body done")
}
