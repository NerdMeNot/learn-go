package main

import (
	"fmt"
	"strconv"
)

func main() {
	// The atoi habit: take the number, ignore the failure. `_` discards the error.
	n, _ := strconv.Atoi("abc")
	fmt.Println(`Atoi("abc") =`, n)
}
