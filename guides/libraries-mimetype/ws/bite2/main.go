package main

import (
	"fmt"

	"github.com/gabriel-vasile/mimetype"

	"example.com/mimetype/pics"
)

func main() {
	for _, c := range []struct {
		name string
		data []byte
	}{
		{"a still PNG", pics.PNG()},
		{"an animated PNG", pics.APNG()},
	} {
		mt := mimetype.Detect(c.data)
		fmt.Printf("%-16s String: %-11s Extension: %-5s Is(\"image/png\"): %-5v Parent: %s\n",
			c.name, mt, mt.Extension(), mt.Is("image/png"), mt.Parent())
	}

	apng := mimetype.Detect(pics.APNG())
	for p := apng; p != nil; p = p.Parent() {
		if p.Is("image/png") {
			fmt.Println("found image/png by walking up from", apng)
		}
	}
}
