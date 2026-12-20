package main

import (
	"fmt"
	"log"
	"os"

	"github.com/unidoc/unioffice/v2/document"
)

func main() {
	doc, err := document.Open(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	for _, p := range doc.Paragraphs() {
		for _, r := range p.Runs() {
			fmt.Printf("%q\n", r.Text())
		}
	}
	fmt.Println("tables:", len(doc.Tables()))
}
