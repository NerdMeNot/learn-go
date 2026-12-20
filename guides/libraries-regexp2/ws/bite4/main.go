package main

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/dlclark/regexp2/v2"
)

func main() {
	patterns := []string{`^(a|b)*$`, `^(?:a|b)*$`}
	for _, n := range []int{10000, 100000, 1000000} {
		input := strings.Repeat("ab", n/2)
		for _, pattern := range patterns {
			ok, err := regexp2.MustCompile(pattern).MatchString(input)
			fmt.Printf("%-11s %7d characters: regexp says %v, regexp2 says %-5v err: %v\n",
				pattern, n, regexp.MustCompile(pattern).MatchString(input), ok, err)
		}
	}
}
