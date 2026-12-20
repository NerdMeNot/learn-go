// The Java habit: a failure you did not handle would have been thrown.
package main

import (
	"fmt"
	"strconv"
)

func main() {
	port, _ := strconv.Atoi("80a")
	fmt.Println("listening on port", port)
}
