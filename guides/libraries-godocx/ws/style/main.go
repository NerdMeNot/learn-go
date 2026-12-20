package main

import (
	"fmt"
	"log"

	"github.com/gomutex/godocx"
)

func main() {
	doc, err := godocx.NewDocument()
	if err != nil {
		log.Fatal(err)
	}

	// The first one is the README's own example. The second spells the same style the way
	// the default template's styles.xml does.
	for _, style := range []string{"List Bullet", "ListBullet", "Intense Quote", "IntenseQuote"} {
		p := doc.AddParagraph("first item")
		p.Style(style)

		found, err := p.GetStyle()
		if err != nil {
			fmt.Printf("Style(%q): %v\n", style, err)
			continue
		}
		fmt.Printf("Style(%q): found, named %q\n", style, found.Name.Val)
	}
}
