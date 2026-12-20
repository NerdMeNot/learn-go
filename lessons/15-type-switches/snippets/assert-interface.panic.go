package main

import "fmt"

type Celsius float64

func main() {
	var v any = Celsius(21.5)
	s := v.(fmt.Stringer) // Celsius has no String method
	fmt.Println(s.String())
}
