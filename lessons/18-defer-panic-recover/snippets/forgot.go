package main

import "fmt"

func bake(haveFlour bool) {
	fmt.Println("oven on")
	if !haveFlour {
		fmt.Println("no flour, giving up")
		return
	}
	fmt.Println("cake baked")
	fmt.Println("oven off")
}

func main() {
	bake(false)
}
