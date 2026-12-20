package main

import (
	"fmt"
	"strconv"
)

func parsePort(s string) (int, error) {
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("parse port %q: %w", s, err)
	}
	return n, nil
}

func main() {
	for _, s := range []string{"8080", "80a"} {
		port, err := parsePort(s)
		if err != nil {
			fmt.Println("bad port:", err)
			continue
		}
		fmt.Println("port", port)
	}
}
