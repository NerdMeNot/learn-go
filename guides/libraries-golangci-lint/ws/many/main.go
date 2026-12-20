package main

import "os"

func main() {
	f, err := os.Create("out.txt")
	if err != nil {
		return
	}
	f.WriteString("one\n")
	f.WriteString("two\n")
	f.WriteString("three\n")
	f.WriteString("four\n")
	f.WriteString("five\n")
}
