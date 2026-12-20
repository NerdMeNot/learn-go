package main

import (
	"fmt"

	"github.com/gabriel-vasile/mimetype"
)

func main() {
	svgs := []struct {
		name string
		text string
	}{
		{"plain circle", `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"><circle r="4"/></svg>`},
		{"with a script", `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"><script>alert(1)</script></svg>`},
		{"no xmlns", `<svg width="8" height="8"><circle r="4"/></svg>`},
		{"xml header, no xmlns", `<?xml version="1.0"?><svg width="8" height="8"/>`},
	}
	for _, s := range svgs {
		mt := mimetype.Detect([]byte(s.text))
		fmt.Printf("%-22s %-26s Is(\"image/svg+xml\"): %v\n", s.name, mt, mt.Is("image/svg+xml"))
	}
}
