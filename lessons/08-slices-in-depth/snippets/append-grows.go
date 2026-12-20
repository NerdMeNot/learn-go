package main

import "fmt"

func main() {
	var scores []int
	for i := range 10 {
		scores = append(scores, i)
		fmt.Println("len:", len(scores), "cap:", cap(scores))
	}
}
