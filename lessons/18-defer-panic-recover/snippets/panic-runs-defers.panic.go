package main

import "fmt"

func main() {
	fmt.Println("oven on")
	defer fmt.Println("oven off")

	tins := []string{"round", "square"}
	i := 2
	fmt.Println("using the", tins[i], "tin")
}
