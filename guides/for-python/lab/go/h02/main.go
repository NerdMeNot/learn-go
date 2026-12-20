package main

import (
	"fmt"
	"strconv"
)

func main() {
	// There is no exception to catch later: the error is a second result,
	// and _ throws it away.
	port, _ := strconv.Atoi("80a")
	fmt.Println("port", port)
}
