package main

import (
	"fmt"
	"log"

	"github.com/johnfercher/maroto/v2"
	"github.com/johnfercher/maroto/v2/pkg/components/text"
	"github.com/johnfercher/maroto/v2/pkg/core"

	"example.com/maroto/readback"
)

func show(title string, m core.Maroto) {
	doc, err := m.Generate()
	if err != nil {
		log.Fatal(err)
	}
	lines, err := readback.Lines(doc.GetBytes())
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(title)
	readback.Print(lines)
}

func main() {
	// A4 is 210 mm wide. The default grid is 12 units, so a column of 4 is a third.
	fmt.Println("page width: 210 mm")
	m := maroto.New()
	m.AddRow(8,
		text.NewCol(4, "one"),
		text.NewCol(4, "two"),
		text.NewCol(4, "three"),
	)
	show("4 + 4 + 4:", m)

	m = maroto.New()
	m.AddRow(8,
		text.NewCol(7, "one"),
		text.NewCol(7, "two"),
		text.NewCol(7, "three"),
	)
	show("7 + 7 + 7:", m)
}
