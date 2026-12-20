package main

import "fmt"

func bake(order int) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("order", order, "failed:", r)
		}
	}()

	tins := []string{"round", "square"}
	fmt.Println("order", order, "goes in the", tins[order], "tin")
}

func main() {
	bake(0)
	bake(5) // there is no tin 5
	bake(1)
}
