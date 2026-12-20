package main

import (
	"fmt"
	"strconv"
)

func main() {
	fmt.Println(strconv.Itoa(-42) + "!")
	fmt.Println(strconv.FormatInt(255, 2), strconv.FormatInt(255, 16))
	fmt.Println(strconv.FormatFloat(1.0/3, 'f', 3, 64), strconv.FormatFloat(0.1, 'g', -1, 64))
	fmt.Println(strconv.Quote("tab\there"), strconv.FormatBool(true))

	buf := []byte("n=")
	buf = strconv.AppendInt(buf, 7, 10) // no string in between
	fmt.Println(string(buf))
}
