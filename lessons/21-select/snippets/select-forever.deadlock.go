package main

import "fmt"

func main() {
	fmt.Println("serving...")
	select {} // no cases: waits forever
}
