package main

import "fmt"

// shorten keeps the first n characters of s, adding "…" when it cuts.
func shorten(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}

func main() {
	for _, name := range []string{"Ana Lima", "José Álvarez", "Zoë"} {
		fmt.Println(shorten(name, 4))
	}
}
