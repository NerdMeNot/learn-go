package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strconv"
)

func main() {
	// The error is a value returned beside the result, checked where the call is.
	n, err := strconv.Atoi("abc")
	if err != nil {
		fmt.Println("Atoi:", err)
	} else {
		fmt.Println("n =", n)
	}

	// errors.Is plays the part of errno == ENOENT, and the message carries context.
	_, err = os.Open("missing.txt")
	if err != nil {
		fmt.Println("Open:", err)
		fmt.Println("errors.Is(err, fs.ErrNotExist):", errors.Is(err, fs.ErrNotExist))
		os.Exit(1)
	}
}
