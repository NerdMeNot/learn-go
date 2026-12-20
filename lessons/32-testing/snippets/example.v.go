package slug

import "strings"

// Slug lowercases title and joins its words with hyphens.
func Slug(title string) string {
	return strings.Join(strings.Fields(strings.ToLower(title)), "-")
}
