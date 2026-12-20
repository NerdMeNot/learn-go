package main

import (
	"fmt"
	"time"
)

type Client struct {
	timeout time.Duration
}

func newClient(t time.Duration) *Client {
	return &Client{timeout: t}
}

// No init and no package-level client: main makes what it needs, in the
// order it is written, and could hand it to a test the same way.
func main() {
	client := newClient(5 * time.Second)
	fmt.Println("client timeout:", client.timeout)
}
