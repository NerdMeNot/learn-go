// Mistake: := inside the loop makes a new err, and the outer one stays nil.
package main

import (
	"fmt"
	"strconv"
)

// sum adds up args, and should report the first one that is not a number.
func sum(args []string) (int, error) {
	var err error
	total := 0
	for _, a := range args {
		n, err := strconv.Atoi(a)
		if err != nil {
			break
		}
		total += n
	}
	return total, err
}

func main() {
	total, err := sum([]string{"1", "two", "3"})
	fmt.Println("total:", total, "err:", err)
}
