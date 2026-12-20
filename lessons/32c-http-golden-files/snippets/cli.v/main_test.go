package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestRun(t *testing.T) {
	path := filepath.Join(t.TempDir(), "log.txt")
	if err := os.WriteFile(path, []byte("Mon 19\nTue 22\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	code := run([]string{"-city", "Lima", path}, &stdout, &stderr)
	if want := "Lima: 2 days\n"; code != 0 || stdout.String() != want {
		t.Errorf("exit %d, stdout %q, stderr %q", code, stdout.String(), stderr.String())
	}
}

func TestRunMistakes(t *testing.T) {
	for _, args := range [][]string{{}, {"-x"}, {"nope.txt"}} {
		var stdout, stderr bytes.Buffer
		code := run(args, &stdout, &stderr)
		if code == 0 {
			t.Errorf("run(%q) = 0, want a failure", args)
		}
		t.Logf("%q: exit %d\n%s", args, code, stderr.String())
	}
}
