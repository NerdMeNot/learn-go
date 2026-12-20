package config

import (
	"fmt"
	"strings"
)

// Parse reads "key = value" lines into a map. White space around keys and
// values is trimmed; blank lines and lines starting with "#" are skipped. A
// value may itself contain "=" (only the first one separates). A line with no
// "=" is an error that names its line number: `line 3: missing "="`.
func Parse(text string) (map[string]string, error) {
	out := map[string]string{}
	for i, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			return nil, fmt.Errorf("line %d: missing %q", i+1, "=")
		}
		out[strings.TrimSpace(key)] = strings.TrimSpace(value)
	}
	return out, nil
}
