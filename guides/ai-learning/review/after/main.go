package main

import "fmt"

type Order struct {
	ID        string
	Cents     int
	Cancelled bool
}

// Total adds up what customers owe, skipping cancelled orders.
func Total(orders []Order) (int, error) {
	sum := 0
	for _, o := range orders {
		if o.Cancelled {
			continue
		}
		if o.Cents < 0 {
			return 0, fmt.Errorf("order %s has a negative amount", o.ID)
		}
		sum += o.Cents
	}
	return sum, nil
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
	total, _ := Total(orders)
	fmt.Println("total:", format(total))
}
