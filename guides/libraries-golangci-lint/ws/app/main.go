package main

import (
	"fmt"
	"os"
	"strings"
)

func shout(s string) string {
	return strings.Title(s) + "!"
}

func debugf(format string, args ...any) {
	fmt.Printf(format, args...)
}

func main() {
	err := os.Remove("old.txt")
	err = os.Remove("older.txt")
	if err != nil {
		fmt.Println(err)
	}
	f, err := os.Create("out.txt")
	if err != nil {
		fmt.Println(err)
		return
	}
	f.WriteString(shout("hello"))
}
