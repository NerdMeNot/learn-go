package main

import (
	"fmt"
	"strconv"
)

func main() {
	total := 0
	var err error
	for _, text := range []string{"10", "20", "x", "5"} {
		var n int
		n, err = strconv.Atoi(text)
		if err != nil {
			break
		}
		total += n
	}
	fmt.Println("total:", total)
	fmt.Println("err:", err)
}
