package main

import (
	"bufio"
	"os"
	"strings"
)

// LoadURLs reads one URL per line from each file. Blank lines and # comments are skipped.
func LoadURLs(paths ...string) ([]string, error) {
	var urls []string
	for _, p := range paths {
		f, err := os.Open(p)
		if err != nil {
			return nil, err
		}
		defer f.Close()

		sc := bufio.NewScanner(f)
		for sc.Scan() {
			line := strings.TrimSpace(sc.Text())
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			urls = append(urls, line)
		}
		if err := sc.Err(); err != nil {
			return nil, err
		}
	}
	return urls, nil
}
