package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/dlclark/regexp2"
)

func main() {
	s := "café ☕ price: 42"

	re := regexp2.MustCompile(`\d+`, 0)
	m, err := re.FindStringMatch(s)
	if err != nil {
		panic(err)
	}
	fmt.Println("Index", m.Index, "Length", m.Length)
	fmt.Printf("s[m.Index:m.Index+m.Length] is %q\n", s[m.Index:m.Index+m.Length])
	fmt.Printf("m.String() is %q\n", m.String())

	// What a timeout looks like in v1.
	slow := regexp2.MustCompile(`^(a+)+$`, 0)
	slow.MatchTimeout = 200 * time.Millisecond
	input := strings.Repeat("a", 5000) + "!"
	_, err = slow.MatchString(input)
	fmt.Println("input is", len(input), "bytes, the timeout error is", len(err.Error()), "bytes")
}
