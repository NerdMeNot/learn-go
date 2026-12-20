package main

import (
	"fmt"
	"os/exec"
	"testing"
)

// This test only runs "go run ." and prints what it says.
func TestShow(t *testing.T) {
	out, _ := exec.Command("go", "run", ".").CombinedOutput()
	fmt.Printf("$ go run .\n%s", out)
}
