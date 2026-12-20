package main

import (
	"fmt"

	"github.com/gosimple/slug"
)

func main() {
	titles := []string{
		"C",
		"C++",
		"C#",
		"Rock & Roll",
		"Rock and Roll",
		"Rock + Roll",
		"🎉",
		"!!!",
		"日本語",
		"привет",
	}
	for _, title := range titles {
		fmt.Printf("%-16q -> %q\n", title, slug.Make(title))
	}
}
