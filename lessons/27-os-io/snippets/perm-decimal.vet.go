package main

import (
	"fmt"
	"os"
)

func main() {
	if err := os.WriteFile("secret.txt", []byte("s3cret"), 644); err != nil {
		fmt.Println(err)
		return
	}
	info, err := os.Stat("secret.txt")
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(info.Mode(), "<- 644 in decimal is 0o1204")
}
