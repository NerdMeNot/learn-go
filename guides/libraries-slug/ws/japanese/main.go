package main

import (
	"fmt"

	"github.com/gosimple/slug"
)

func main() {
	for _, city := range []string{"東京", "京都", "大阪", "北京", "Москва", "Αθήνα"} {
		fmt.Printf("%-8s -> %s\n", city, slug.Make(city))
	}
}
