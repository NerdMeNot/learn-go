package main

import "fmt"

func main() {
	scores := map[string]int{"ana": 1}
	p := &scores["ana"]
	fmt.Println(*p)
}
