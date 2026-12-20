package main

import (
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

func main() {
	var lines []string
	for _, it := range catalog() {
		lines = append(lines, format(it))
	}
	fmt.Println(strings.Join(lines, "\n"))
}
