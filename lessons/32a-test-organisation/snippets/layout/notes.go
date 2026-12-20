// Package notes keeps short notes.
package notes

import "strings"

// Title is the first line of a note.
func Title(note string) string {
	first, _, _ := strings.Cut(note, "\n")
	return strings.TrimSpace(first)
}
