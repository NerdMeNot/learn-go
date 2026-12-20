// The everyday shape: check, add context, return.
package main

import (
	"fmt"
	"strconv"
	"strings"
)

type Config struct {
	Host string
	Port int
}

func parsePort(s string) (int, error) {
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("parse port %q: %w", s, err)
	}
	if n < 1 || n > 65535 {
		return 0, fmt.Errorf("port %d out of range 1-65535", n)
	}
	return n, nil
}

func parseConfig(text string) (Config, error) {
	host, port, ok := strings.Cut(text, ":")
	if !ok {
		return Config{}, fmt.Errorf("parse config %q: want host:port", text)
	}
	p, err := parsePort(port)
	if err != nil {
		return Config{}, fmt.Errorf("parse config: %w", err)
	}
	return Config{Host: host, Port: p}, nil
}

func main() {
	for _, in := range []string{"localhost:8080", "localhost:eighty", "localhost:99999", "localhost"} {
		cfg, err := parseConfig(in)
		if err != nil {
			fmt.Println("error:", err)
			continue
		}
		fmt.Printf("ok: %+v\n", cfg)
	}
}
