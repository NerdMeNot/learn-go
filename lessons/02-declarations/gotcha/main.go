package main

import (
	"fmt"
	"strconv"
)

// sum adds up the numbers in fields, and stops at the first one that is not a number.
func sum(fields []string) (int, error) {
	total := 0
	var err error
	for _, f := range fields {
		n, err := strconv.Atoi(f)
		if err != nil {
			break
		}
		total += n
	}
	return total, err
}

func main() {
	total, err := sum([]string{"10", "20", "x", "5"})
	fmt.Println("total:", total)
	fmt.Println("err:", err)
}
