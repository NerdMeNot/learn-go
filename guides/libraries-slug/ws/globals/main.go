package main

import (
	"fmt"

	"github.com/gosimple/slug"
)

// sitemapName is code from a team that wants short, upper-case names.
func sitemapName(s string) string {
	slug.Lowercase = false
	slug.MaxLength = 12
	return slug.Make(s)
}

func main() {
	title := "How to Cook a Perfect Risotto"

	fmt.Println("blog:   ", slug.Make(title))
	fmt.Println("sitemap:", sitemapName(title))
	fmt.Println("blog:   ", slug.Make(title))
}
