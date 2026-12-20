package generic

import "encoding"

// ParseLines parses each non-blank line of text into a T, using the
// UnmarshalText method that *T has (netip.Addr, time.Time and many others do).
// On a bad line it returns an error that names the line number, counted from 1.
func ParseLines[T any, PT interface {
	*T
	encoding.TextUnmarshaler
}](text string) ([]T, error) {
	panic("TODO: split on \\n, skip blank lines, PT(&v).UnmarshalText; wrap errors with the line number")
}
