package app

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestBuild(t *testing.T) {
	fmt.Println("lib version:", LibVersion())
	run(t, "go build .")
	run(t, "go build ./steal")
}

// run runs a command in this module, as a reader would in a terminal, and
// prints the command and everything it says. The test only shows the output.
func run(t *testing.T, command string) {
	t.Helper()
	args := strings.Fields(command)
	var env []string
	for strings.Contains(args[0], "=") {
		env, args = append(env, args[0]), args[1:]
	}
	cmd := exec.Command(args[0], args[1:]...)
	cmd.Env = append(os.Environ(), env...)
	out, err := cmd.CombinedOutput()
	fmt.Printf("$ %s\n%s", command, out)
	if err != nil {
		fmt.Println(err)
	}
}
