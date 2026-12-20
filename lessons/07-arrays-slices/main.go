package main

import "fmt"

func main() {
	var week [7]int // an array: its length is part of its type
	week[0] = 3
	fmt.Println("week:", week, "len:", len(week))

	scores := []int{90, 85, 77} // a slice: a view that can grow
	scores = append(scores, 60)
	fmt.Println("scores:", scores, "len:", len(scores))
	fmt.Println("first two:", scores[:2])
	fmt.Println("last:", scores[len(scores)-1])

	total := 0
	for _, s := range scores {
		total += s
	}
	fmt.Println("total:", total)
}
