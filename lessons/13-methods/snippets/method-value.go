package main

import "fmt"

type Counter struct{ n int }

func (c *Counter) Inc() { c.n++ }

func main() {
	var c Counter
	inc := c.Inc // a method value: Inc bound to &c
	inc()
	inc()
	fmt.Println("after inc():", c.n)

	f := (*Counter).Inc // a method expression: the receiver becomes the first argument
	f(&c)
	fmt.Println("after f(&c):", c.n)
}
