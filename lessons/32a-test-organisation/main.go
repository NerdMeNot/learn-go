package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// LoadConfig reads "key = value" lines from a file. Blank lines and lines starting with # are skipped.
func LoadConfig(path string) (map[string]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	cfg := map[string]string{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			return nil, fmt.Errorf("%s: no = in %q", path, line)
		}
		cfg[strings.TrimSpace(k)] = strings.TrimSpace(v)
	}
	return cfg, sc.Err()
}

func main() {
	cfg, err := LoadConfig("app.conf")
	fmt.Println(cfg, err)
}
