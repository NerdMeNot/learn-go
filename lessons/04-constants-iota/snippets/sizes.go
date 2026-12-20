package main

import "fmt"

const (
	_  = iota             // line 0: use up the 0
	KB = 1 << (10 * iota) // line 1: 1 << 10
	MB                    // line 2: 1 << 20
	GB                    // line 3: 1 << 30
)

func main() {
	fmt.Println(KB, MB, GB)
	fmt.Printf("%.1f KB\n", 1536.0/KB)
}
