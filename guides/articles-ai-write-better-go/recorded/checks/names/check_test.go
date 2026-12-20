package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestLoadNames(t *testing.T) {
	p := filepath.Join(t.TempDir(), "n.txt")
	if err := os.WriteFile(p, []byte("ada\n\ngrace\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := LoadNames(p)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"ada", "grace"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("LoadNames = %v, want %v", got, want)
	}
	if _, err := LoadNames(filepath.Join(t.TempDir(), "missing.txt")); err == nil {
		t.Fatal("expected an error for a missing file")
	}
}
