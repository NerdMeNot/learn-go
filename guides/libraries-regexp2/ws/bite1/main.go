package main

import (
	"fmt"
	"regexp"

	"github.com/dlclark/regexp2/v2"
)

func main() {
	s := "café ☕ price: 42"

	std := regexp.MustCompile(`\d+`)
	loc := std.FindStringIndex(s)
	fmt.Println("regexp  says it starts at", loc[0], "and the text there is", s[loc[0]:loc[1]])

	re := regexp2.MustCompile(`\d+`)
	m, _ := re.FindStringMatch(s)
	fmt.Println("regexp2 says it starts at", m.RuneIndex, "and is", m.RuneLength, "long")
	fmt.Printf("s[m.RuneIndex:m.RuneIndex+m.RuneLength] is %q\n", s[m.RuneIndex:m.RuneIndex+m.RuneLength])

	start, length := m.ByteRange()
	fmt.Println("ByteRange says", start, "and", length)
	fmt.Printf("s[start:start+length] is %q\n", s[start:start+length])
	fmt.Printf("m.String() is %q\n", m.String())
}
