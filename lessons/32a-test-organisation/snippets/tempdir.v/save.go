package save

import (
	"os"
	"path/filepath"
)

// Save writes text to name inside dir.
func Save(dir, name, text string) error {
	return os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644)
}
