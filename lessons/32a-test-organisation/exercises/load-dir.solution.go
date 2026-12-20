package conf

import (
	"os"
	"path/filepath"
	"strings"
)

// LoadDir reads every file ending in .conf directly inside dir (not in subfolders) and
// returns their contents by file name, without the extension: "db.conf" becomes "db".
// A missing dir is an error; an empty one gives an empty, non-nil map.
func LoadDir(dir string) (map[string]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	out := map[string]string{}
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || filepath.Ext(name) != ".conf" {
			continue
		}
		b, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			return nil, err
		}
		out[strings.TrimSuffix(name, ".conf")] = string(b)
	}
	return out, nil
}
