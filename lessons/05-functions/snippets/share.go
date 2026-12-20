package main

import "fmt"

func share(sweets, kids int) (int, int) {
	return sweets / kids, sweets % kids
}

func main() {
	each, left := share(17, 5)
	fmt.Println("each:", each, "left over:", left)

	_, spare := share(9, 4)
	fmt.Println("only the spare:", spare)
}
