package main

import (
	"fmt"
	"strconv"
	"strings"
)

type Point struct{ X, Y int }

func main() {
	p := Point{3, 4}
	fmt.Printf("%v %+v %T\n", p, p, p)
	fmt.Printf("[%5.1f] [%-5s] [%05d] %q\n", 3.14159, "go", 42, "hi")

	parts := strings.Split("ana, 30 ,  Lisbon", ",")
	for i, s := range parts {
		parts[i] = strings.TrimSpace(s)
	}
	fmt.Println(len(parts), strings.Join(parts, "|"))

	age, err := strconv.Atoi(parts[1])
	fmt.Println("age:", age+1, err)

	_, err = strconv.Atoi("thirty")
	fmt.Println("error:", err)

	var b strings.Builder
	for i := range 3 {
		fmt.Fprintf(&b, "%d;", i)
	}
	fmt.Println(b.String())
}
