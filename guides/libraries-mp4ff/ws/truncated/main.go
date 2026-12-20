package main

import (
	"fmt"

	"github.com/Eyevinn/mp4ff/mp4"
)

func main() {
	f, err := mp4.ReadMP4File("data/init_truncated.mp4")
	fmt.Println("error:", err)
	fmt.Println("file is nil:", f == nil)
	for _, box := range f.Children {
		fmt.Println("box:", box.Type())
	}
	fmt.Println("moov is nil:", f.Moov == nil)
}
