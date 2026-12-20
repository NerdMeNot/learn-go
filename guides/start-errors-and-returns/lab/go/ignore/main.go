// Mistake: throwing the error away with _.
package main

import (
	"fmt"
	"strconv"
)

func main() {
	port, _ := strconv.Atoi("80a")
	fmt.Printf("listening on :%d\n", port)
}
