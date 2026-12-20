package tour

import (
	"fmt"
	"os/exec"
	"testing"
)

// TestGofmt runs gofmt on a badly formatted file and prints what it says:
// -l lists files that need formatting, -d shows the change it would make.
func TestGofmt(t *testing.T) {
	for _, args := range [][]string{{"-l", "testdata/messy.go.txt"}, {"-d", "testdata/messy.go.txt"}} {
		out, _ := exec.Command("gofmt", args...).CombinedOutput()
		fmt.Printf("$ gofmt %s %s\n%s", args[0], args[1], out)
	}
}
