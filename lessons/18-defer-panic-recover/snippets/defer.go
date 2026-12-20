package main

import "fmt"

func bake(haveFlour bool) {
	fmt.Println("oven on")
	defer fmt.Println("oven off")

	if !haveFlour {
		fmt.Println("no flour, giving up")
		return
	}
	fmt.Println("cake baked")
}

func main() {
	bake(false)
	fmt.Println("---")
	bake(true)
}
