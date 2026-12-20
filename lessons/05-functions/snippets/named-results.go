package main

import "fmt"

func share(sweets, kids int) (each, left int) {
	each = sweets / kids
	left = sweets % kids
	return
}

func main() {
	each, left := share(17, 5)
	fmt.Println("each:", each, "left over:", left)
}
