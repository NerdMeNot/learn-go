package main

import (
	"fmt"
	"strings"

	"github.com/johnfercher/go-tree/node"
	"github.com/johnfercher/maroto/v2"
	"github.com/johnfercher/maroto/v2/pkg/components/text"
	"github.com/johnfercher/maroto/v2/pkg/core"
)

func printTree(n *node.Node[core.Structure], depth int) {
	d := n.GetData()
	if d.Type == "maroto" {
		fmt.Println("document")
	} else {
		fmt.Printf("%s%s %v\n", strings.Repeat("  ", depth), d.Type, d.Value)
	}
	for _, next := range n.GetNexts() {
		printTree(next, depth+1)
	}
}

func main() {
	m := maroto.New()
	m.AddRow(10, text.NewCol(8, "Desk lamp"), text.NewCol(4, "49.00"))
	m.AddRow(10, text.NewCol(8, "HDMI cable"), text.NewCol(4, "21.75"))
	printTree(m.GetStructure(), 0)

	// No PDF was made, so this is quick enough for a unit test.
	long := maroto.New()
	for i := 1; i <= 60; i++ {
		long.AddRow(8, text.NewCol(12, fmt.Sprintf("Line %d", i)))
	}
	fmt.Println("60 rows of 8 mm are", len(long.GetStructure().GetNexts()), "pages")
}
