package main

import "fmt"

var version = "1.0" // package level: var works here, := does not

func main() {
	var a int         // type, no value: the zero value, 0
	var b = 2.5       // value, no type: float64 from the value
	var c, d = 1, "x" // several at once, each with its own type
	e := true         // the short form: declare and assign

	var (
		host = "localhost"
		port = 8080
	)

	fmt.Println("a:", a, "b:", b, "c:", c, "d:", d, "e:", e)
	fmt.Println("host:", host, "port:", port, "version:", version)
	fmt.Printf("types: %T %T %T %T %T\n", a, b, c, d, e)
}
