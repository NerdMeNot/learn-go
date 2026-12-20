package main

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/dlclark/regexp2/v2"
	"github.com/dlclark/regexp2/v2/compat"
)

// check takes either engine: *regexp.Regexp and the adapter both fit.
func check(re compat.Matcher, s string) bool {
	return re.MatchString(s)
}

func main() {
	fmt.Println("regexp:", check(regexp.MustCompile(`^\d+$`), "42"))

	base := regexp2.MustCompile(`^(a+)+$`)
	base.MatchTimeout = 200 * time.Millisecond
	re := compat.Wrap(base)

	fmt.Println("adapter, quick input:", check(re, "aaaa"))

	defer func() {
		fmt.Println("recovered:", recover())
	}()
	fmt.Println(check(re, strings.Repeat("a", 40)+"!"))
}
