package tour

import (
	"fmt"
	"os/exec"
	"testing"
)

// This test only runs "go build ./..." and prints what it says.
func TestShow(t *testing.T) {
	out, _ := exec.Command("go", "build", "./...").CombinedOutput()
	fmt.Printf("$ go build ./...\n%s", out)
}
