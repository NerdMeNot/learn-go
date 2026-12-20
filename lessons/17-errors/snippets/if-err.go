package main

import (
	"fmt"
	"strconv"
)

func main() {
	days, err := strconv.Atoi("14")
	fmt.Println("days:", days, "err:", err)

	days, err = strconv.Atoi("two weeks")
	if err != nil {
		fmt.Println("days:", days)
		fmt.Println("err:", err)
		return
	}
	fmt.Println("see you in", days, "days")
}
