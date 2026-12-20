package generic

import (
	"encoding"
	"fmt"
	"strings"
)

// ParseLines parses each non-blank line of text into a T, using the
// UnmarshalText method that *T has (netip.Addr, time.Time and many others do).
// On a bad line it returns an error that names the line number, counted from 1.
func ParseLines[T any, PT interface {
	*T
	encoding.TextUnmarshaler
}](text string) ([]T, error) {
	out := []T{}
	for i, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		var v T
		if err := PT(&v).UnmarshalText([]byte(line)); err != nil {
			return nil, fmt.Errorf("line %d: %w", i+1, err)
		}
		out = append(out, v)
	}
	return out, nil
}
