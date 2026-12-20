package main

import (
	"fmt"
	"os"
	"os/exec"
)

// Runs `go doc strings.Builder`, so the output below is the real command's.
func main() {
	out, err := exec.Command("go", "doc", "strings.Builder").CombinedOutput()
	fmt.Print(string(out))
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
