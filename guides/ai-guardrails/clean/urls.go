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
		more, err := readURLs(p)
		if err != nil {
			return nil, err
		}
		urls = append(urls, more...)
	}
	return urls, nil
}

func readURLs(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var urls []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		urls = append(urls, line)
	}
	return urls, sc.Err()
}
