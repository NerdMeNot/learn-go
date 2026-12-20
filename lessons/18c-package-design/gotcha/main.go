package main

import (
	"fmt"
	"time"
)

var timeout time.Duration

// init sets up the configuration before anything else uses it.
func init() {
	timeout = 5 * time.Second
}

// client is made from the configuration.
var client = newClient(timeout)

type Client struct {
	timeout time.Duration
}

func newClient(t time.Duration) *Client {
	return &Client{timeout: t}
}

func main() {
	fmt.Println("client timeout:", client.timeout)
}
