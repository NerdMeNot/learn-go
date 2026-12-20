package main

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

type Server struct {
	addr    string
	timeout time.Duration
}

// NewServer checks its arguments and fills in a default for the timeout.
func NewServer(addr string, timeout time.Duration) (*Server, error) {
	if addr == "" {
		return nil, errors.New("server: empty address")
	}
	if timeout == 0 {
		timeout = 30 * time.Second
	}
	return &Server{addr: addr, timeout: timeout}, nil
}

func main() {
	s, err := NewServer("localhost:8080", 0)
	fmt.Println("server:", s.addr, s.timeout, err)

	_, err = NewServer("", 5*time.Second)
	fmt.Println("error:", err)

	var b strings.Builder // no constructor: the zero value is ready to use
	b.WriteString("zero value, ")
	b.WriteString("ready")
	fmt.Println(b.String())
}
