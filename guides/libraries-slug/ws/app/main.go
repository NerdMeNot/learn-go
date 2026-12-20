package main

import (
	"fmt"

	"github.com/gosimple/slug"
)

func main() {
	titles := []string{
		"Crème brûlée & café au lait!",
		"Hellö Wörld хелло ворлд",
		"影師",
	}
	for _, title := range titles {
		fmt.Printf("%-30q -> %s\n", title, slug.Make(title))
	}

	// The same German title, with and without telling slug it is German.
	title := "Müller & Söhne"
	fmt.Println()
	fmt.Printf("%-30q -> %s\n", title, slug.Make(title))
	fmt.Printf("%-30q -> %s  (MakeLang \"de\")\n", title, slug.MakeLang(title, "de"))

	fmt.Println()
	fmt.Println(slug.IsSlug("creme-brulee"), slug.IsSlug("Crème brûlée"))
}
