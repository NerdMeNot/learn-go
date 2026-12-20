package main

import (
	"fmt"
	"strconv"
)

func parsePort(s string) int {
	port, _ := strconv.Atoi(s)
	return port
}

func main() {
	fmt.Println("port:", parsePort("80a"))
}
