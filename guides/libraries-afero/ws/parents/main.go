package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/afero"
)

const base = "/tmp/forgiving"

type check struct {
	name string
	do   func(fs afero.Fs) string
}

func main() {
	checks := []check{
		{"write into a folder that doesn't exist", func(fs afero.Fs) string {
			err := afero.WriteFile(fs, filepath.Join(base, "2026", "log.txt"), []byte("ok\n"), 0o644)
			return fmt.Sprint(err)
		}},
		{"create a folder inside a file", func(fs afero.Fs) string {
			afero.WriteFile(fs, filepath.Join(base, "notes.txt"), []byte("hi\n"), 0o644)
			err := fs.MkdirAll(filepath.Join(base, "notes.txt", "sub"), 0o755)
			return fmt.Sprint(err)
		}},
		{"remove a folder that isn't empty", func(fs afero.Fs) string {
			fs.MkdirAll(filepath.Join(base, "old"), 0o755)
			afero.WriteFile(fs, filepath.Join(base, "old", "keep.txt"), []byte("hi\n"), 0o644)
			err := fs.Remove(filepath.Join(base, "old"))
			_, dirErr := fs.Stat(filepath.Join(base, "old"))
			_, fileErr := fs.Stat(filepath.Join(base, "old", "keep.txt"))
			return fmt.Sprintf("remove: %v\n          the folder afterwards: %v\n          the file inside it: %v", err, dirErr, fileErr)
		}},
	}

	for _, c := range checks {
		mem := afero.NewMemMapFs()
		mem.MkdirAll(base, 0o755)

		os.RemoveAll(base)
		os.MkdirAll(base, 0o755)

		fmt.Println(c.name)
		fmt.Println("  memory:", c.do(mem))
		fmt.Println("  disk:  ", c.do(afero.NewOsFs()))
	}
	os.RemoveAll(base)
}
