package config

import "io/fs"

// ReadConfig reads the file name from fsys. On failure it returns an error
// that starts with "read config: ", wraps the error from fs.ReadFile with %w,
// and does not repeat the file name, which that error already gives.
func ReadConfig(fsys fs.FS, name string) ([]byte, error) {
	panic("TODO: fs.ReadFile, then fmt.Errorf with a short context and %w")
}
