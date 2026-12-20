package main

import "fmt"

func connect(host string, port int, timeout float64) string {
	return fmt.Sprintf("%s:%d timeout=%v", host, port, timeout)
}

func main() {
	fmt.Println(connect("db"))
}
