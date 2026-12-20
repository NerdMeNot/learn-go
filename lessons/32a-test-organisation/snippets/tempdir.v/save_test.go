package save

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSave(t *testing.T) {
	var dir string
	t.Run("writes", func(t *testing.T) {
		dir = t.TempDir() // a new, empty folder for this subtest
		t.Logf("folder named after the test: %v", strings.Contains(dir, "TestSave"))
		if err := Save(dir, "note.txt", "hello"); err != nil {
			t.Fatal(err)
		}
		got, err := os.ReadFile(filepath.Join(dir, "note.txt"))
		if err != nil || string(got) != "hello" {
			t.Fatalf("read back %q, %v", got, err)
		}
	})
	// The subtest has ended, and its folder and everything in it are gone.
	_, err := os.Stat(dir)
	t.Logf("after the subtest, the folder exists: %v", !os.IsNotExist(err))
}
