package site

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadConfig(t *testing.T) {
	t.Run("in the site folder", func(t *testing.T) {
		t.Chdir("testdata/site") // new in Go 1.24; undone when the subtest ends
		wd, _ := os.Getwd()
		t.Log("working folder:", filepath.Base(wd))
		got, err := LoadConfig()
		if err != nil || got != "title = Hello" {
			t.Fatalf("LoadConfig() = %q, %v", got, err)
		}
	})
	wd, _ := os.Getwd()
	t.Log("back in:", filepath.Base(wd))
}
