package slug

import "strings"

// Slug turns a title into the end of a web address: "Go Testing" becomes "go-testing".
func Slug(title string) string {
	words := strings.Fields(strings.ToLower(title))
	return strings.Join(words, "-")
}
