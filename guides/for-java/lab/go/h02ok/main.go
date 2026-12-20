// The Go way: check the error where it is returned.
package main

import (
	"fmt"
	"strconv"
)

func main() {
	port, err := strconv.Atoi("80a")
	if err != nil {
		fmt.Println("bad port:", err)
		return
	}
	fmt.Println("listening on port", port)
}
