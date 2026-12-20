package main

import (
	"fmt"
	"os"
	"regexp"
	"sync"
)

// Nobody gets to sign up as admin7, or Admin_7, or ADMIN-7.
var reserved = sync.OnceValue(compilePatterns)

func compilePatterns() []*regexp.Regexp {
	patterns := make([]*regexp.Regexp, 50_000)
	for i := range patterns {
		patterns[i] = regexp.MustCompile(fmt.Sprintf(`(?i)^admin[-_.]?%d$`, i))
	}
	return patterns
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("hello")
		return
	}
	for _, p := range reserved() {
		if p.MatchString(os.Args[1]) {
			fmt.Println("sorry, that name is reserved")
			return
		}
	}
	fmt.Println("that name is yours")
}
