package main

import (
	"fmt"
	"strconv"
)

func main() {
	id := 65
	label := "user-" + strconv.Itoa(id)
	fmt.Println(label)
}
