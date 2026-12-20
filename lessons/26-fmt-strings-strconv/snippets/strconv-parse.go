package main

import (
	"errors"
	"fmt"
	"strconv"
)

func main() {
	n, err := strconv.Atoi("42")
	fmt.Println(n, err)

	_, err = strconv.Atoi(" 42") // no trimming: the space is an error
	fmt.Println(err)

	_, err = strconv.Atoi("")
	fmt.Println(err)

	// ParseInt(s, base, bitSize): the result must fit in bitSize bits.
	b, err := strconv.ParseInt("300", 10, 8)
	fmt.Println(b, err) // out of range: the nearest value that fits, and an error

	h, _ := strconv.ParseInt("ff", 16, 64)
	x, _ := strconv.ParseInt("0x1f", 0, 64) // base 0: the prefix decides
	fmt.Println(h, x)

	var numErr *strconv.NumError
	if errors.As(err, &numErr) {
		fmt.Printf("func=%s input=%q range=%v\n", numErr.Func, numErr.Num, errors.Is(err, strconv.ErrRange))
	}

	f, _ := strconv.ParseFloat("2.5e3", 64)
	ok, err := strconv.ParseBool("yes")
	fmt.Println(f, ok, err)
}
