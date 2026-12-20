package main

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

// writeConfig is a helper: it puts text in a file in a fresh temporary folder.
func writeConfig(t *testing.T, text string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "app.conf") // removed when the test ends
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { t.Log("cleanup: the helper's, registered second, runs first") })
	return path
}

func TestLoadConfig(t *testing.T) {
	t.Cleanup(func() { t.Log("cleanup: the test's, registered first, runs last") })
	path := writeConfig(t, "# shop settings\nport = 8080\nname = shop\n")
	cfg, err := LoadConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg["port"] != "8080" || cfg["name"] != "shop" || len(cfg) != 2 {
		t.Errorf("LoadConfig = %v, want port 8080 and name shop", cfg)
	}
}

func TestLoadConfigMissing(t *testing.T) {
	_, err := LoadConfig(filepath.Join(t.TempDir(), "missing.conf"))
	if !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("err = %v, want fs.ErrNotExist", err)
	}
}
