package main

import (
	"bytes"
	"fmt"

	"example.com/imagemetademo/internal/photo"
	"github.com/evanoberholster/imagemeta"
)

func main() {
	for _, offset := range []string{"", "+01:00"} {
		jpg := photo.JPEG(photo.Tags{Taken: "2026:07:04 09:00:00", Offset: offset})
		ex, err := imagemeta.Decode(bytes.NewReader(jpg))
		if err != nil {
			fmt.Println(err)
			continue
		}
		t := ex.OriginalDate()
		fmt.Printf("offset tag %-8q -> %v   unix %d\n", offset, t, t.Unix())
	}
}
