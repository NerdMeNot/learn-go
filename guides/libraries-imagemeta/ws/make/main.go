package main

import (
	"bytes"
	"fmt"

	"example.com/imagemetademo/internal/photo"
	"github.com/evanoberholster/imagemeta"
)

func main() {
	for _, make := range []string{
		"Canon",
		"CANON INC.",
		"Acme",
		"Acme Camera Co., Ltd.",
	} {
		jpg := photo.JPEG(photo.Tags{Make: make, Model: "Z-Test"})
		ex, err := imagemeta.Decode(bytes.NewReader(jpg))
		if err != nil {
			fmt.Println(err)
			continue
		}
		fmt.Printf("file says %-24q library says %q\n", make, ex.IFD0.Make)
	}
}
