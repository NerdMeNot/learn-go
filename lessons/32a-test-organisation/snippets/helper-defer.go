package main

import (
	"fmt"
	"os"
)

// newFile is a helper: it creates a file and hands it back, ready to write.
func newFile() *os.File {
	f, err := os.Create("notes.txt")
	if err != nil {
		panic(err)
	}
	defer f.Close() // tidy up, but when?
	return f
}

func main() {
	f := newFile()
	_, err := f.WriteString("milk\n")
	fmt.Println("error:", err)
}
