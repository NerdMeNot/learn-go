package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	// /dev/full is a Linux device that fails every write with "no space left".
	f, err := os.OpenFile("/dev/full", os.O_WRONLY, 0)
	if err != nil {
		fmt.Println(err)
		return
	}

	_, err = f.Write([]byte("hello\n"))
	fmt.Println("os.File write:", err)

	w := bufio.NewWriter(f)
	_, err = fmt.Fprintln(w, "hello")
	fmt.Println("buffered write:", err) // nothing has reached the file yet
	fmt.Println("Flush:", w.Flush())
	fmt.Println("Close:", f.Close())
}
