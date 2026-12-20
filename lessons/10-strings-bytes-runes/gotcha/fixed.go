package main

import "fmt"

// shorten keeps the first n characters of s, adding "…" when it cuts.
// It counts runes (characters), not bytes.
func shorten(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n]) + "…"
}

func main() {
	for _, name := range []string{"Ana Lima", "José Álvarez", "Zoë"} {
		fmt.Println(shorten(name, 4))
	}
}
