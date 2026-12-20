package main

import (
	"archive/zip"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"regexp"

	"github.com/gomutex/godocx"
)

const core = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<cp:coreProperties xmlns:cp="http://schemas.openxmlformats.org/package/2006/metadata/core-properties" xmlns:dc="http://purl.org/dc/elements/1.1/" xmlns:dcterms="http://purl.org/dc/terms/" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance">
  <dc:title>Invoice 1042</dc:title>
  <dc:creator>Acme Billing</dc:creator>
  <dcterms:created xsi:type="dcterms:W3CDTF">2026-12-18T09:00:00Z</dcterms:created>
  <dcterms:modified xsi:type="dcterms:W3CDTF">2026-12-18T09:00:00Z</dcterms:modified>
</cp:coreProperties>`

func main() {
	dir, err := os.MkdirTemp("", "godocx")
	if err != nil {
		log.Fatal(err)
	}
	defer os.RemoveAll(dir)

	plain := filepath.Join(dir, "plain.docx")
	fixed := filepath.Join(dir, "fixed.docx")

	// A new document, saved as it is.
	doc, err := godocx.NewDocument()
	if err != nil {
		log.Fatal(err)
	}
	doc.AddParagraph("Hello")
	if err := doc.SaveTo(plain); err != nil {
		log.Fatal(err)
	}

	// The same, with our own docProps/core.xml put in the file map before saving.
	doc, err = godocx.NewDocument()
	if err != nil {
		log.Fatal(err)
	}
	doc.AddParagraph("Hello")
	doc.FileMap.Store("docProps/core.xml", []byte(core))
	if err := doc.SaveTo(fixed); err != nil {
		log.Fatal(err)
	}

	show("plain", plain)
	show("fixed", fixed)
}

var tags = regexp.MustCompile(`<(dc:creator|dc:description|dcterms:created)[^/>]*>([^<]*)<`)

func show(label, path string) {
	zr, err := zip.OpenReader(path)
	if err != nil {
		log.Fatal(err)
	}
	defer zr.Close()

	for _, f := range zr.File {
		if f.Name != "docProps/core.xml" {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			log.Fatal(err)
		}
		b, _ := io.ReadAll(rc)
		rc.Close()

		for _, m := range tags.FindAllStringSubmatch(string(b), -1) {
			fmt.Printf("%-5s %-16s %q\n", label, m[1], m[2])
		}
	}
}
