package main

import (
	"flag"
	"fmt"
	"strings"
)

type Item struct {
	Name  string
	Price float64
}

func catalog() []Item {
	return []Item{
		{"pencil", 0.5},
		{"notebook", 3.25},
		{"eraser", 0.75},
		{"ruler", 1.5},
		{"stapler", 7.0},
		{"tape", 2.0},
	}
}

func format(it Item) string {
	return fmt.Sprintf("%-10s %6.2f", it.Name, it.Price)
}

// limitItems returns at most n items. n <= 0 means no limit.
func limitItems(items []Item, n int) []Item {
	if n <= 0 || n >= len(items) {
		return items
	}
	return items[:n]
}

func main() {
	limit := flag.Int("limit", 0, "maximum number of items to print (0 = no limit)")
	flag.Parse()

	var lines []string
	for _, it := range limitItems(catalog(), *limit) {
		lines = append(lines, format(it))
	}
	fmt.Println(strings.Join(lines, "\n"))
}
