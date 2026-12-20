package main

import (
	"fmt"
	"strings"
)

var s string

func main() {
	short, long := "ab", strings.Repeat("x", 64)
	s = short
	stop := make(chan bool)
	go func() {
		for i := 0; ; i++ {
			select {
			case <-stop:
				return
			default:
			}
			if i%2 == 0 {
				s = long
			} else {
				s = short
			}
		}
	}()
	torn := 0
	for range 10_000_000 {
		v := s
		if len(v) != 2 && len(v) != 64 {
			torn++
		} else if len(v) == 2 && v[0] == 'x' || len(v) == 64 && v[0] == 'a' {
			torn++
		}
	}
	close(stop)
	fmt.Println("strings that were neither value:", torn)
}
