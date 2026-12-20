// Comma ok: a second result that is a bool, not an error.
package main

import "fmt"

func main() {
	ages := map[string]int{"ana": 31}
	age, ok := ages["bo"]
	fmt.Println("map lookup:", age, ok)
	fmt.Println("map lookup, one result:", ages["bo"])

	var v any = "hello"
	s, ok := v.(string)
	fmt.Println("assert string:", s, ok)
	n, ok := v.(int)
	fmt.Println("assert int:", n, ok)

	ch := make(chan int, 1)
	ch <- 5
	close(ch)
	x, ok := <-ch
	fmt.Println("receive:", x, ok)
	x, ok = <-ch
	fmt.Println("receive after close:", x, ok)

	fmt.Println("assert int, one result:")
	fmt.Println(v.(int))
}
