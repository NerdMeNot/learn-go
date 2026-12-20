package main

import (
	"fmt"
	"strconv"
)

func main() {
	first, err := strconv.Atoi("12")
	fmt.Println("first:", first, "err:", err)

	second, err := strconv.Atoi("x")
	fmt.Println("second:", second, "err:", err)
}
