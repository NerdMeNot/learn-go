package main

import (
	"fmt"

	"github.com/gosimple/slug"
)

func main() {
	title := "How to Cook a Perfect Risotto"

	slug.MaxLength = 20
	fmt.Printf("smart cut at 20:  %q\n", slug.Make(title))

	// Cut at exactly MaxLength instead of at a whole word.
	slug.EnableSmartTruncate = false
	fmt.Printf("plain cut at 20:  %q\n", slug.Make(title))

	// The same setting, before anyone has chosen a MaxLength.
	slug.MaxLength = 0
	fmt.Printf("plain, no limit:  %q\n", slug.Make(title))
}
