package main

import (
	"fmt"
	"strconv"
)

func main() {
	count, err := strconv.Atoi("3")
	fmt.Println(count+1, err)

	_, err = strconv.Atoi("three")
	fmt.Println(err)

	_, err = strconv.Atoi(" 3") // a space in front
	fmt.Println(err)

	price, err := strconv.ParseFloat("2.25", 64)
	fmt.Println(price*2, err)
}
