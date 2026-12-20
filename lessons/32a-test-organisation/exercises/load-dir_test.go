package conf

import (
	"errors"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"testing"
)

// write creates the files named in files (paths may include a folder) under a new TempDir.
func write(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, text := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestLoadDir(t *testing.T) {
	cases := []struct {
		name  string
		files map[string]string
		want  map[string]string
	}{
		{"two files", map[string]string{"db.conf": "host=x", "app.conf": "port=1"}, map[string]string{"db": "host=x", "app": "port=1"}},
		{"other extensions skipped", map[string]string{"db.conf": "a", "notes.txt": "b", "db.conf.bak": "c"}, map[string]string{"db": "a"}},
		{"subfolders skipped", map[string]string{"top.conf": "a", "old/db.conf": "b"}, map[string]string{"top": "a"}},
		{"a folder named x.conf", map[string]string{"x.conf/inner.txt": "b"}, map[string]string{}},
		{"empty folder", map[string]string{}, map[string]string{}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := LoadDir(write(t, c.files))
			if err != nil {
				t.Fatalf("LoadDir error: %v", err)
			}
			if got == nil || !maps.Equal(got, c.want) {
				t.Errorf("LoadDir = %#v, want %#v", got, c.want)
			}
		})
	}
}

func TestLoadDirMissing(t *testing.T) {
	_, err := LoadDir(filepath.Join(t.TempDir(), "nope"))
	if !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("LoadDir(missing) error = %v, want fs.ErrNotExist", err)
	}
}
