package rows

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCount(t *testing.T) {
	want := map[string]int{"basic.csv": 2, "header-only.csv": 0, "windows-lines.csv": 1}
	// go test runs in the package's folder, so "testdata/..." is a path relative to this file.
	files, err := filepath.Glob(filepath.Join("testdata", "*.csv"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no inputs: %v", err)
	}
	for _, path := range files {
		name := filepath.Base(path)
		t.Run(name, func(t *testing.T) {
			f, err := os.Open(path)
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()
			got, err := Count(f)
			if err != nil || got != want[name] {
				t.Errorf("Count(%s) = %d, %v; want %d", name, got, err, want[name])
			}
		})
	}
}
