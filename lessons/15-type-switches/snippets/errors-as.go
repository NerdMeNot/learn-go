package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
)

func main() {
	_, err := os.Open("/no/such/file")
	fmt.Println("err:", err)

	// os.Open's error is a *fs.PathError, so a type assertion works here.
	if pe, ok := err.(*fs.PathError); ok {
		fmt.Println("assertion: op", pe.Op, "path", pe.Path)
	}

	// Wrapped with %w, the outer error is a different type, and the
	// assertion misses. errors.As looks through the wrapping.
	wrapped := fmt.Errorf("loading config: %w", err)
	_, ok := wrapped.(*fs.PathError)
	fmt.Println("assertion on wrapped:", ok)

	var pe *fs.PathError
	fmt.Println("errors.As on wrapped:", errors.As(wrapped, &pe), pe.Path)
}
