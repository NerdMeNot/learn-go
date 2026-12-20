package main

import "fmt"

func checksum(data []byte) int {
	var scratch [len(data)]byte // C's variable-length array
	copy(scratch[:], data)
	sum := 0
	for _, b := range scratch {
		sum += int(b)
	}
	return sum
}

func main() {
	fmt.Println(checksum([]byte("go")))
}
