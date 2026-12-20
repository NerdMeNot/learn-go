package main

import (
	"fmt"
	"time"
)

// Options holds the optional settings. Its zero value means "use the defaults",
// and the field names do the job of keyword arguments.
type Options struct {
	Port    int
	Timeout time.Duration
}

func connect(host string, opt Options) string {
	if opt.Port == 0 {
		opt.Port = 5432
	}
	if opt.Timeout == 0 {
		opt.Timeout = 10 * time.Second
	}
	return fmt.Sprintf("%s:%d timeout=%v", host, opt.Port, opt.Timeout)
}

func main() {
	fmt.Println(connect("db", Options{}))
	fmt.Println(connect("db", Options{Timeout: 2500 * time.Millisecond}))
}
