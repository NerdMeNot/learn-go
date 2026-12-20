package main

import (
	"fmt"
	"log"

	"github.com/johnfercher/maroto/v2"
	"github.com/johnfercher/maroto/v2/pkg/components/text"
	"github.com/johnfercher/maroto/v2/pkg/core"

	"example.com/maroto/readback"
)

func newReport() core.Maroto {
	m := maroto.New()
	m.AddRow(10, text.NewCol(12, "Monthly report"))
	return m
}

func pages(m core.Maroto) int {
	doc, err := m.Generate()
	if err != nil {
		log.Fatal(err)
	}
	n, err := readback.Pages(doc.GetBytes())
	if err != nil {
		log.Fatal(err)
	}
	return n
}

func main() {
	m := newReport()
	fmt.Println("first Generate: ", pages(m), "page(s)")
	fmt.Println("second Generate:", pages(m), "page(s)")
	fmt.Println("third Generate: ", pages(m), "page(s)")

	// GetStructure closes the page in progress too.
	m = newReport()
	m.GetStructure()
	fmt.Println("GetStructure, then Generate:", pages(m), "page(s)")

	fmt.Println("a fresh report each time:", pages(newReport()), "page(s)")
}
