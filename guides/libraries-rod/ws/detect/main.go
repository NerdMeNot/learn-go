// Chromium is installed. What does Rod's default launcher do about it?
package main

import (
	"fmt"

	"github.com/go-rod/rod/lib/launcher"
)

func main() {
	path, found := launcher.LookPath()
	fmt.Printf("LookPath: %q found=%v\n\n", path, found)

	u, err := launcher.New().Launch()
	fmt.Printf("launcher.New().Launch() url: %q\n", u)
	fmt.Println("error:", err)
}
