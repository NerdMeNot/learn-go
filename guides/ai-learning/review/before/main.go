package main

import "fmt"

type Order struct {
	ID        string
	Cents     int
	Cancelled bool
}

// Total adds up what customers owe.
func Total(orders []Order) int {
	sum := 0
	for _, o := range orders {
		sum += o.Cents
	}
	return sum
}

func format(cents int) string {
	return fmt.Sprintf("$%d.%02d", cents/100, cents%100)
}

func main() {
	orders := []Order{
		{"a1", 1250, false},
		{"a2", 899, true},
		{"a3", -500, false},
	}
	total := Total(orders)
	fmt.Println("total:", format(total))
}
