package main

import "os"

func main() {
	f, _ := os.Create("out.txt")
	f.WriteString("hello\n")
}
