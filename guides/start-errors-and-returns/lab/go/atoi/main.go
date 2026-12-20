// strconv.Atoi returns two results: the number, and an error.
package main

import (
	"fmt"
	"strconv"
)

func main() {
	n, err := strconv.Atoi("42")
	fmt.Println(n, err)

	n, err = strconv.Atoi("forty-two")
	fmt.Println(n, err)
	fmt.Printf("err is a %T\n", err)

	// The two results can go straight into another call as its arguments.
	fmt.Println(strconv.Atoi("7"))
}
