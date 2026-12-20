package wordcount

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestCount(t *testing.T) {
	if got := Count("The cat, the hat")["the"]; got != 2 {
		t.Errorf(`Count(...)["the"] = %d, want 2`, got)
	}
}

func TestLayout(t *testing.T) {
	run(t, "go list ./...")
	run(t, "go run ./cmd/wc The cat saw the hat")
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
