// Package menu reads the café's lunch menu.
package menu

import (
	"bufio"
	"os"
)

// Read returns the dishes in a file, one per line.
func Read(path string) []string {
	f, err := os.Open(path)
	if err != nil {
		panic(err)
	}
	defer f.Close()

	var dishes []string
	lines := bufio.NewScanner(f)
	for lines.Scan() {
		dishes = append(dishes, lines.Text())
	}
	if err := lines.Err(); err != nil {
		panic(err)
	}
	return dishes
}
