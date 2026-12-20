package main

import (
	"bytes"
	"fmt"
	"strings"
	"sync"
)

type Counter struct {
	mu sync.Mutex // the zero Mutex is unlocked and ready
	n  map[string]int
}

func main() {
	var sb strings.Builder // ready to use, no constructor
	sb.WriteString("built ")
	sb.WriteString("from zero")
	fmt.Println(sb.String())

	var buf bytes.Buffer // an empty buffer
	fmt.Fprintf(&buf, "%d bytes so far", buf.Len())
	fmt.Println(buf.String())

	var names []string // nil, and append works on it
	names = append(names, "ada", "grace")
	fmt.Println(names, len(names))

	var c Counter
	c.mu.Lock()
	fmt.Println("locked a zero Mutex; reading a nil map gives", c.n["x"])
	c.mu.Unlock()
}
