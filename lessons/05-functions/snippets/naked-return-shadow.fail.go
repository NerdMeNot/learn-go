package main

import (
	"fmt"
	"strconv"
)

func port(s string) (p int, err error) {
	p = 8080
	if s != "" {
		p, err := strconv.Atoi(s)
		if err != nil {
			return // which p and err?
		}
		fmt.Println("parsed:", p)
	}
	return
}

func main() {
	fmt.Println(port("9000"))
}
