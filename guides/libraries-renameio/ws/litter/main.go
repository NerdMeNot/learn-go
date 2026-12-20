package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/google/renameio/v2"
)

func main() {
	if err := os.MkdirAll("data", 0o755); err != nil {
		panic(err)
	}
	t, err := renameio.NewPendingFile(filepath.Join("data", "settings.conf"))
	if err != nil {
		panic(err)
	}
	if _, err := t.WriteString("theme=light\n"); err != nil {
		panic(err)
	}
	fmt.Println("temp file is in:", filepath.Dir(t.Name()))
	fmt.Println("dying before CloseAtomicallyReplace or Cleanup...")
	os.Exit(1)
}
