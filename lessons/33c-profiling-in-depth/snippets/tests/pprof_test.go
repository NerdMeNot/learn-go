package queue

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"testing"
)

// TestMain runs the tests, then does what a second terminal command would: go tool pprof
// -top on each profile the flags asked for. (go test writes them when m.Run returns.)
func TestMain(m *testing.M) {
	code := m.Run()
	for _, name := range []string{"test.blockprofile", "test.mutexprofile"} {
		if p := flag.Lookup(name).Value.String(); p != "" {
			fmt.Println("$ go tool pprof -top -nodecount=5", p)
			cmd := exec.Command("go", "tool", "pprof", "-top", "-nodecount=5", p)
			cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
			if err := cmd.Run(); err != nil {
				panic(err)
			}
		}
	}
	os.Exit(code)
}
