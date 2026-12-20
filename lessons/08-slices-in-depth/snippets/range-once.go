package main

import "fmt"

func main() {
	s := []int{1, 2, 3}
	for i, v := range s { // the length is read once, before the loop
		s = append(s, v*10)
		fmt.Println("step", i, "len now", len(s))
	}
	fmt.Println("s:", s)
}
