package main

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/gomutex/godocx"
)

const header = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>`

// A small .docx written by hand, using plain WordprocessingML: a hyperlink,
// a bookmark and a PAGE field, each in the paragraph.
var parts = map[string]string{
	"[Content_Types].xml": header + `<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">` +
		`<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>` +
		`<Default Extension="xml" ContentType="application/xml"/>` +
		`<Override PartName="/word/document.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"/>` +
		`<Override PartName="/word/styles.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.styles+xml"/>` +
		`</Types>`,
	"_rels/.rels": header + `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` +
		`<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="word/document.xml"/>` +
		`</Relationships>`,
	"word/_rels/document.xml.rels": header + `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` +
		`<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/styles" Target="styles.xml"/>` +
		`<Relationship Id="rId2" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/hyperlink" Target="https://go.dev/doc/" TargetMode="External"/>` +
		`</Relationships>`,
	"word/styles.xml": header + `<w:styles xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main">` +
		`<w:style w:type="paragraph" w:default="1" w:styleId="Normal"><w:name w:val="Normal"/></w:style></w:styles>`,
	"word/document.xml": header + `<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><w:body>` +
		`<w:p>` +
		`<w:r><w:t xml:space="preserve">Read the </w:t></w:r>` +
		`<w:bookmarkStart w:id="0" w:name="intro"/>` +
		`<w:hyperlink r:id="rId2"><w:r><w:t>Go docs</w:t></w:r></w:hyperlink>` +
		`<w:bookmarkEnd w:id="0"/>` +
		`<w:r><w:t xml:space="preserve"> first. This is page </w:t></w:r>` +
		`<w:r><w:fldChar w:fldCharType="begin"/></w:r>` +
		`<w:r><w:instrText xml:space="preserve"> PAGE </w:instrText></w:r>` +
		`<w:r><w:fldChar w:fldCharType="separate"/></w:r>` +
		`<w:r><w:t>1</w:t></w:r>` +
		`<w:r><w:fldChar w:fldCharType="end"/></w:r>` +
		`<w:r><w:t>.</w:t></w:r>` +
		`</w:p></w:body></w:document>`,
}

func main() {
	dir, err := os.MkdirTemp("", "godocx")
	if err != nil {
		log.Fatal(err)
	}
	defer os.RemoveAll(dir)

	before := filepath.Join(dir, "before.docx")
	after := filepath.Join(dir, "after.docx")
	writeDocx(before)

	// Open it, change nothing, save it under another name.
	doc, err := godocx.OpenDocument(before)
	if err != nil {
		log.Fatal(err)
	}
	if err := doc.SaveTo(after); err != nil {
		log.Fatal(err)
	}

	for _, f := range []struct{ label, path string }{{"before", before}, {"after", after}} {
		xml := documentXML(f.path)
		fmt.Printf("%-6s text: %q\n", f.label, text(xml))
		fmt.Printf("       hyperlink=%d bookmarkStart=%d fldChar=%d instrText=%d\n",
			strings.Count(xml, "<w:hyperlink"), strings.Count(xml, "<w:bookmarkStart"),
			strings.Count(xml, "<w:fldChar"), strings.Count(xml, "<w:instrText"))
	}
}

func writeDocx(path string) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, name := range []string{"[Content_Types].xml", "_rels/.rels", "word/_rels/document.xml.rels", "word/styles.xml", "word/document.xml"} {
		w, err := zw.Create(name)
		if err != nil {
			log.Fatal(err)
		}
		io.WriteString(w, parts[name])
	}
	if err := zw.Close(); err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
		log.Fatal(err)
	}
}

func documentXML(path string) string {
	zr, err := zip.OpenReader(path)
	if err != nil {
		log.Fatal(err)
	}
	defer zr.Close()
	for _, f := range zr.File {
		if f.Name == "word/document.xml" {
			rc, err := f.Open()
			if err != nil {
				log.Fatal(err)
			}
			defer rc.Close()
			b, _ := io.ReadAll(rc)
			return string(b)
		}
	}
	log.Fatal("no word/document.xml")
	return ""
}

// text joins everything inside <w:t>...</w:t>, which is what a reader sees.
func text(xml string) string {
	var out strings.Builder
	for {
		i := strings.Index(xml, "<w:t")
		if i < 0 {
			return out.String()
		}
		xml = xml[i+4:]
		if xml[0] != '>' && xml[0] != ' ' {
			continue
		}
		start := strings.Index(xml, ">") + 1
		end := strings.Index(xml, "</w:t>")
		out.WriteString(xml[start:end])
		xml = xml[end:]
	}
}
