package main

import (
	"fmt"
	"io"
	"strings"
)

func main() {
	r := strings.NewReader("hi")
	for {
		b, err := r.ReadByte()
		if err == io.EOF {
			fmt.Println("end of input")
			break
		}
		fmt.Printf("read %q\n", b)
	}
}
