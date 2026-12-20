package main

import (
	"fmt"
	"os"
)

func main() {
	me, _ := os.Executable() // "where am I on disk?"
	fmt.Println(me)
}
