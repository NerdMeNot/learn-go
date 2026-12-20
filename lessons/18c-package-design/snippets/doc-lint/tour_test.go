package tour

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestLint(t *testing.T) {
	run(t, "go vet ./report")
	run(t, "staticcheck ./report")
	run(t, "staticcheck -checks ST1000,ST1020,ST1021,ST1022 ./report")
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
