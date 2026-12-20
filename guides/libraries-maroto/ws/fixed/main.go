package main

import (
	"fmt"
	"log"

	"github.com/johnfercher/maroto/v2"
	"github.com/johnfercher/maroto/v2/pkg/components/text"
	"github.com/johnfercher/maroto/v2/pkg/core"

	"example.com/maroto/readback"
)

const description = "Standing desk mat, anti-fatigue, extra thick, black"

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
	// Rows are 6 mm tall, and the first row starts 10 mm from the top.
	m := maroto.New()
	m.AddRow(6, text.NewCol(2, description), text.NewCol(10, "39.00"))
	m.AddRow(6, text.NewCol(2, "HDMI cable"), text.NewCol(10, "7.25"))
	show("fixed rows:", m)

	m = maroto.New()
	m.AddAutoRow(text.NewCol(2, description), text.NewCol(10, "39.00"))
	m.AddAutoRow(text.NewCol(2, "HDMI cable"), text.NewCol(10, "7.25"))
	show("auto rows:", m)
}
