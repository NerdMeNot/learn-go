package main

import (
	"fmt"
	"os"

	"github.com/otiai10/gosseract/v2"
)

func main() {
	client := gosseract.NewClient()
	defer client.Close()

	err := client.SetImage("missing.png")
	fmt.Println("SetImage on a file that isn't there:", err)

	if err := os.WriteFile("notes.txt", []byte("remember the milk\n"), 0o644); err != nil {
		panic(err)
	}
	err = client.SetImage("notes.txt")
	fmt.Println("SetImage on a text file:", err)

	text, err := client.Text()
	fmt.Printf("Text: %q, %v\n", text, err)
}
