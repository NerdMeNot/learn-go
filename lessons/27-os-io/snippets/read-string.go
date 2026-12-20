package main

import (
	"bufio"
	"fmt"
	"io"
	"strings"
)

func main() {
	// strings.NewReader lets us read a string as if it were a file.
	text := "buy milk\n" + strings.Repeat("x", 70_000) + "\nfix bike"
	r := bufio.NewReader(strings.NewReader(text))

	for {
		line, err := r.ReadString('\n')
		if line != "" {
			fmt.Println("got", len(line), "bytes")
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			fmt.Println(err)
			return
		}
	}
}
