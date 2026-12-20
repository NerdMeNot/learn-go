package main

import (
	"fmt"
	"strconv"
)

// port reads a port number, or gives 8080 when s is empty.
func port(s string) (p int, err error) {
	p = 8080
	if s != "" {
		p, err = strconv.Atoi(s) // = fills in the results we already have
		if err != nil {
			return 0, err
		}
		fmt.Println("parsed:", p)
	}
	return
}

func main() {
	p, err := port("9000")
	fmt.Println("port:", p, "err:", err)
}
