package main

import (
	"fmt"
	"strings"
	"testing"
)

func main() {
	plus := testing.AllocsPerRun(10, func() {
		s := ""
		for range 100 {
			s += "x" // a new string every time
		}
	})
	builder := testing.AllocsPerRun(10, func() {
		var b strings.Builder
		for range 100 {
			b.WriteString("x")
		}
		_ = b.String()
	})
	fmt.Println("allocations with +=:     ", plus)
	fmt.Println("allocations with Builder:", builder)
}
