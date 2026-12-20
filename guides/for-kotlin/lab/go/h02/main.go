// The Kotlin habit: toInt() throws, toIntOrNull() gives null, and either way you notice.
package main

import (
	"fmt"
	"strconv"
)

func main() {
	port, _ := strconv.Atoi("80a")
	fmt.Println("listening on port", port)
}
