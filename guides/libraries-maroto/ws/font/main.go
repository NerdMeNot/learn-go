package main

import (
	"fmt"
	"log"

	"github.com/johnfercher/maroto/v2"
	"github.com/johnfercher/maroto/v2/pkg/components/text"
	"github.com/johnfercher/maroto/v2/pkg/config"
	"github.com/johnfercher/maroto/v2/pkg/consts/fontstyle"
	"github.com/johnfercher/maroto/v2/pkg/core"
	"github.com/johnfercher/maroto/v2/pkg/fontrepository"
	"github.com/johnfercher/maroto/v2/pkg/props"
	"golang.org/x/image/font/gofont/goregular"

	"example.com/maroto/readback"
)

var names = []string{"Zoë Müller", "Łukasz Żółć", "Γιώργος", "Дмитрий", "山田太郎"}

func addNames(m core.Maroto) core.Maroto {
	for _, n := range names {
		m.AddRow(8, text.NewCol(12, n))
	}
	return m
}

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
	for i, l := range lines {
		fmt.Printf("  wanted %-14q got %q\n", names[i], l.Text)
	}
}

func main() {
	show("default font (Arial):", addNames(maroto.New()))

	fonts, err := fontrepository.New().
		AddUTF8FontFromBytes("go", fontstyle.Normal, goregular.TTF).
		Load()
	if err != nil {
		log.Fatal(err)
	}
	cfg := config.NewBuilder().
		WithCustomFonts(fonts).
		WithDefaultFont(&props.Font{Family: "go"}).
		Build()
	show("with a UTF-8 font registered:", addNames(maroto.New(cfg)))
}
