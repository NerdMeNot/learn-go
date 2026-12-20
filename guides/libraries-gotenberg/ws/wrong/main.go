package main

import (
	"fmt"
	"log"
	"strings"

	"example.com/gotenbergdemo/gb"
	"example.com/gotenbergdemo/mkpdf"
)

func main() {
	a := gb.File{Name: "a.pdf", Data: mkpdf.Make("A")}
	b := gb.File{Name: "b.pdf", Data: mkpdf.Make("B")}

	try := func(what, route string, fields map[string]string, files ...gb.File) {
		r, err := gb.Post(route, fields, files...)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("%s\n  %s -> %d %s\n\n", what, route, r.Status, strings.TrimSpace(string(r.Body)))
	}

	try("A route from Gotenberg 8:", "/forms/pdfengines/merge", nil, a, b)
	try("A field from Gotenberg 8:", "/forms/pdf/merge", map[string]string{"merge": "true"}, a, b)
	try("A field from Gotenberg 8, on a route that rotates:", "/forms/pdf/rotate", map[string]string{"angle": "90", "rotateAngle": "90"}, a)
	try("A typo in a field name:", "/forms/pdf/rotate", map[string]string{"angle": "90", "pagez": "1"}, a)
	try("A file with no .pdf on its name:", "/forms/pdf/info", nil, gb.File{Name: "report", Data: a.Data})
	try("What the card promises, HTML to PDF:", "/forms/chromium/convert/html", nil,
		gb.File{Name: "index.html", Data: []byte("<h1>Hello</h1>")})
}
