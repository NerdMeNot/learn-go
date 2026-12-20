package main

import (
	"os/exec"
	"strings"
	"testing"
)

// Run the actual program, and look at what it prints.
func TestEveryTodoIsDone(t *testing.T) {
	out, err := exec.Command("go", "run", ".").CombinedOutput()
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if strings.Contains(string(out), "[ ]") {
		t.Errorf("asked for every todo to be done, got:\n%s", out)
	}
}
