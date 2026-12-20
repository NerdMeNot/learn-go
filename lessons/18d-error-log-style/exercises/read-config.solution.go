package config

import (
	"fmt"
	"io/fs"
)

// ReadConfig reads the file name from fsys. On failure it returns an error
// that starts with "read config: ", wraps the error from fs.ReadFile with %w,
// and does not repeat the file name, which that error already gives.
func ReadConfig(fsys fs.FS, name string) ([]byte, error) {
	data, err := fs.ReadFile(fsys, name)
	if err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}
	return data, nil
}
