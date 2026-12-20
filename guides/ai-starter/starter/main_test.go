package main

import (
	"strings"
	"testing"
)

func TestRunReadsStdinWhenNoFiles(t *testing.T) {
	var out strings.Builder
	if err := run(nil, strings.NewReader("a b\nc\n"), &out); err != nil {
		t.Fatal(err)
	}
	if want := "2 lines  3 words  6 bytes\n"; out.String() != want {
		t.Errorf("output = %q, want %q", out.String(), want)
	}
}

func TestRunReportsAMissingFile(t *testing.T) {
	var out strings.Builder
	if err := run([]string{"no-such-file.txt"}, nil, &out); err == nil {
		t.Error("run on a missing file returned nil, want an error")
	}
}
