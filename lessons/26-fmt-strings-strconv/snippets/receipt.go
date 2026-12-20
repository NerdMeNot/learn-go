package main

import (
	"fmt"
	"strconv"
	"strings"
)

func main() {
	list := "apples, 3, 0.50\nbread, 1, 2.25"

	var receipt strings.Builder
	total := 0.0
	for _, line := range strings.Split(list, "\n") {
		parts := strings.Split(line, ",")
		name := strings.TrimSpace(parts[0])
		count, err1 := strconv.Atoi(strings.TrimSpace(parts[1]))
		price, err2 := strconv.ParseFloat(strings.TrimSpace(parts[2]), 64)
		if err1 != nil || err2 != nil {
			fmt.Println("bad line:", line)
			return
		}
		cost := float64(count) * price
		total += cost
		fmt.Fprintf(&receipt, "%-8s %2d %6.2f\n", name, count, cost)
	}
	fmt.Fprintf(&receipt, "%-11s %6.2f\n", "total", total)

	fmt.Print(receipt.String())
}
