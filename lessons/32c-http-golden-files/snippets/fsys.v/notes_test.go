package notes

import (
	"maps"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"
)

// In memory: no files at all.
func TestTitlesMapFS(t *testing.T) {
	fsys := fstest.MapFS{
		"notes/go.md":     {Data: []byte("# Learning Go\nslices, maps")},
		"notes/tea.md":    {Data: []byte("# Tea\noolong")},
		"notes/draft.txt": {Data: []byte("not markdown")},
	}
	got, err := Titles(fsys)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"notes/go.md": "Learning Go", "notes/tea.md": "Tea"}
	if !maps.Equal(got, want) {
		t.Errorf("Titles = %v, want %v", got, want)
	}
}

// On disk: the same function on a real folder, made in t.TempDir.
func TestTitlesDisk(t *testing.T) {
	dir := t.TempDir()
	os.Mkdir(filepath.Join(dir, "notes"), 0o755)
	os.WriteFile(filepath.Join(dir, "notes", "go.md"), []byte("# Learning Go\n"), 0o644)
	got, err := Titles(os.DirFS(dir))
	if err != nil {
		t.Fatal(err)
	}
	if got["notes/go.md"] != "Learning Go" || len(got) != 1 {
		t.Errorf("Titles = %v", got)
	}
}
