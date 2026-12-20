package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/afero"
)

// report reads every .txt file in dir, counts its lines and writes
// the counts to report.txt in the same folder. It takes the filesystem
// as an argument, so it doesn't care whether it's a disk or memory.
func report(fs afero.Fs, dir string) error {
	entries, err := afero.ReadDir(fs, dir)
	if err != nil {
		return err
	}
	var b strings.Builder
	for _, e := range entries {
		if filepath.Ext(e.Name()) != ".txt" || e.Name() == "report.txt" {
			continue
		}
		data, err := afero.ReadFile(fs, filepath.Join(dir, e.Name()))
		if err != nil {
			return err
		}
		fmt.Fprintf(&b, "%s: %d\n", e.Name(), strings.Count(string(data), "\n"))
	}
	return afero.WriteFile(fs, filepath.Join(dir, "report.txt"), []byte(b.String()), 0o644)
}

// seed puts two small notes files into dir.
func seed(fs afero.Fs, dir string) error {
	if err := fs.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	if err := afero.WriteFile(fs, filepath.Join(dir, "monday.txt"), []byte("call Sam\nbuy milk\n"), 0o644); err != nil {
		return err
	}
	return afero.WriteFile(fs, filepath.Join(dir, "tuesday.txt"), []byte("dentist\n"), 0o644)
}

// run does the same job on whatever filesystem it's given and prints the report.
func run(label string, fs afero.Fs, dir string) {
	if err := seed(fs, dir); err != nil {
		fmt.Println(label, "seed:", err)
		return
	}
	if err := report(fs, dir); err != nil {
		fmt.Println(label, "report:", err)
		return
	}
	out, err := afero.ReadFile(fs, filepath.Join(dir, "report.txt"))
	if err != nil {
		fmt.Println(label, "read:", err)
		return
	}
	fmt.Printf("%s\n%s\n", label, out)
}

func main() {
	// In memory: nothing here touches the disk.
	run("in memory:", afero.NewMemMapFs(), "/notes")

	// Is there now a /notes folder on this machine?
	_, err := os.Stat("/notes")
	fmt.Println("on the real disk:", err)
	fmt.Println()

	// The same function on a real folder.
	dir, err := os.MkdirTemp("", "notes")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer os.RemoveAll(dir)
	run("on disk:", afero.NewOsFs(), dir)
}
