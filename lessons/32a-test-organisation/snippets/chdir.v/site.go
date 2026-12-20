package site

import (
	"os"
	"strings"
)

// LoadConfig reads site.conf from the current folder, as a command-line tool would.
func LoadConfig() (string, error) {
	b, err := os.ReadFile("site.conf")
	return strings.TrimSpace(string(b)), err
}
