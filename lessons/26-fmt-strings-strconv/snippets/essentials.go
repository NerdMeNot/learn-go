package main

import (
	"fmt"
	"strings"
)

func main() {
	s := "Go is fun, Go is fast"
	fmt.Println(strings.Contains(s, "fun"), strings.HasPrefix(s, "Go"), strings.HasSuffix(s, "!"))
	fmt.Println(strings.Index(s, "is"), strings.LastIndex(s, "is"), strings.Index(s, "Rust"))
	fmt.Println(strings.Count(s, "Go"))
	fmt.Println(strings.ReplaceAll(s, "Go", "Gopher"))
	fmt.Println(strings.Replace(s, "Go", "Gopher", 1))
	fmt.Println(strings.ToUpper(s), strings.Repeat("-", 5))
	fmt.Println(strings.EqualFold("Straße", "STRASSE"), strings.EqualFold("Go", "GO"))
	fmt.Println(strings.Join([]string{"a", "b", "c"}, ", "))
}
