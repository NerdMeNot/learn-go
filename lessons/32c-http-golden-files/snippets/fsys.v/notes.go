package notes

import (
	"io/fs"
	"strings"
)

// Titles returns the first line of every .md file in the notes folder.
// It takes an fs.FS, so it reads from disk, an embedded folder or a test's map alike.
func Titles(fsys fs.FS) (map[string]string, error) {
	paths, err := fs.Glob(fsys, "notes/*.md")
	if err != nil {
		return nil, err
	}
	titles := map[string]string{}
	for _, p := range paths {
		b, err := fs.ReadFile(fsys, p)
		if err != nil {
			return nil, err
		}
		first, _, _ := strings.Cut(string(b), "\n")
		titles[p] = strings.TrimPrefix(first, "# ")
	}
	return titles, nil
}
