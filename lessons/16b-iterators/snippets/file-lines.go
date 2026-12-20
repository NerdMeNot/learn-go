package main

import (
	"bufio"
	"fmt"
	"iter"
	"os"
	"path/filepath"
)

// Lines opens the file when the loop starts and closes it when the loop ends,
// however it ends. An error is passed to the loop as the second value.
func Lines(path string) iter.Seq2[string, error] {
	return func(yield func(string, error) bool) {
		f, err := os.Open(path)
		if err != nil {
			yield("", err)
			return
		}
		defer func() {
			f.Close()
			fmt.Println("  (Lines: file closed)")
		}()
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			if !yield(sc.Text(), nil) {
				return
			}
		}
		if err := sc.Err(); err != nil {
			yield("", err)
		}
	}
}

func main() {
	path := filepath.Join(os.TempDir(), "todo.txt")
	os.WriteFile(path, []byte("buy milk\nfix the bike\ncall Ana\nwater plants\n"), 0o644)
	defer os.Remove(path)

	fmt.Println("first two lines:")
	n := 0
	for line, err := range Lines(path) {
		if err != nil {
			fmt.Println("error:", err)
			break
		}
		fmt.Println(" ", line)
		n++
		if n == 2 {
			break
		}
	}
	fmt.Println("after the loop")

	for _, err := range Lines("/no/such/file") {
		fmt.Println("error:", err)
	}
}
