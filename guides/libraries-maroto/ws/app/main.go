package main

import (
	"fmt"
	"log"

	"github.com/johnfercher/maroto/v2"
	"github.com/johnfercher/maroto/v2/pkg/components/col"
	"github.com/johnfercher/maroto/v2/pkg/components/text"
	"github.com/johnfercher/maroto/v2/pkg/config"
	"github.com/johnfercher/maroto/v2/pkg/consts/align"
	"github.com/johnfercher/maroto/v2/pkg/consts/fontstyle"
	"github.com/johnfercher/maroto/v2/pkg/props"

	"example.com/maroto/readback"
)

type item struct {
	name  string
	qty   int
	price float64
}

func main() {
	items := []item{
		{"Desk lamp", 2, 24.50},
		{"HDMI cable", 3, 7.25},
		{"Standing desk mat", 1, 39.00},
	}

	cfg := config.NewBuilder().
		WithPageNumber().
		Build()
	m := maroto.New(cfg)

	m.AddRows(text.NewRow(12, "Invoice 1042", props.Text{
		Size:  16,
		Style: fontstyle.Bold,
	}))
	m.AddRow(8,
		text.NewCol(6, "Acme Ltd"),
		text.NewCol(6, "18 December 2026", props.Text{Align: align.Right}),
	)
	m.AddRow(6) // a gap

	m.AddRow(8,
		text.NewCol(6, "Item", props.Text{Style: fontstyle.Bold}),
		text.NewCol(2, "Qty", props.Text{Style: fontstyle.Bold, Align: align.Right}),
		text.NewCol(2, "Price", props.Text{Style: fontstyle.Bold, Align: align.Right}),
		text.NewCol(2, "Total", props.Text{Style: fontstyle.Bold, Align: align.Right}),
	)
	var sum float64
	for _, it := range items {
		line := float64(it.qty) * it.price
		sum += line
		m.AddRow(6,
			text.NewCol(6, it.name),
			text.NewCol(2, fmt.Sprint(it.qty), props.Text{Align: align.Right}),
			text.NewCol(2, fmt.Sprintf("%.2f", it.price), props.Text{Align: align.Right}),
			text.NewCol(2, fmt.Sprintf("%.2f", line), props.Text{Align: align.Right}),
		)
	}
	m.AddRow(10,
		col.New(10),
		text.NewCol(2, fmt.Sprintf("%.2f", sum), props.Text{Style: fontstyle.Bold, Align: align.Right, Top: 3}),
	)

	doc, err := m.Generate()
	if err != nil {
		log.Fatal(err)
	}
	if err := doc.Save("invoice.pdf"); err != nil {
		log.Fatal(err)
	}

	// Read it back to see what we made.
	b := doc.GetBytes()
	pages, err := readback.Pages(b)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("invoice.pdf: %d bytes, %d page\n", len(b), pages)
	lines, err := readback.Lines(b)
	if err != nil {
		log.Fatal(err)
	}
	readback.Print(lines)
}
