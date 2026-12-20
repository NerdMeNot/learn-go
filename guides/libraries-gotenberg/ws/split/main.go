package main

import (
	"archive/zip"
	"bytes"
	"fmt"
	"log"

	"example.com/gotenbergdemo/gb"
	"example.com/gotenbergdemo/mkpdf"
)

func main() {
	three := gb.File{Name: "report.pdf", Data: mkpdf.Make("Page 1", "Page 2", "Page 3")}
	one := gb.File{Name: "letter.pdf", Data: mkpdf.Make("Just one page")}

	for _, try := range []struct {
		file  gb.File
		every string
	}{{three, "1"}, {three, "5"}, {one, "1"}} {
		r, err := gb.Post("/forms/pdf/split", map[string]string{"every": try.every}, try.file)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("%s, every=%s: %d %s\n", try.file.Name, try.every, r.Status, r.Header.Get("Content-Type"))

		if r.Header.Get("Content-Type") == "application/zip" {
			z, err := zip.NewReader(bytes.NewReader(r.Body), int64(len(r.Body)))
			if err != nil {
				log.Fatal(err)
			}
			for _, f := range z.File {
				fmt.Println("   in the zip:", f.Name)
			}
		}
	}
}
