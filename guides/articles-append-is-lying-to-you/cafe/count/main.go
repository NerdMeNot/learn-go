// Tries every menu from 1 dish to 17, and asks what the vegetarian got.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"example.com/cafe/menu"
)

func main() {
	dir, err := os.MkdirTemp("", "cafe")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "lunch.txt")

	for n := 1; n <= 17; n++ {
		if err := os.WriteFile(path, []byte(strings.Repeat("dish\n", n)), 0o644); err != nil {
			panic(err)
		}
		lunch := menu.Read(path)

		vegetarian := append(lunch, "mushroom risotto")
		_ = append(lunch, "roast chicken")

		fmt.Printf("%2d on the menu   room for %2d   spare slots %d   vegetarian gets %s\n",
			n, cap(lunch), cap(lunch)-len(lunch), vegetarian[n])
	}
}
