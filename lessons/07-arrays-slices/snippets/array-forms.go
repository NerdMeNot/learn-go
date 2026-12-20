package main

import "fmt"

func main() {
	rest := [...]string{"sat", "sun"} // [...] means: count them for me
	fmt.Printf("%v is a %T\n", rest, rest)
	fmt.Println(rest == [2]string{"sat", "sun"})
}
