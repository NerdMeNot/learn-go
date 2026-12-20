package main

import (
	"fmt"
	"regexp"
	"strconv"

	"github.com/dlclark/regexp2/v2"
)

func main() {
	std := regexp.MustCompile(`^\d+$`)
	dotnet := regexp2.MustCompile(`^\d+$`)
	strict := regexp2.MustCompile(`^\d+$`, regexp2.RE2)

	test := func(re *regexp2.Regexp, s string) bool {
		ok, err := re.MatchString(s)
		if err != nil {
			panic(err)
		}
		return ok
	}

	fmt.Printf("%-8s %-8s %-9s %-13s %s\n", "input", "regexp", "regexp2", "regexp2 RE2", "strconv.Atoi")
	for _, s := range []string{"42", "42\n", "٤٢"} {
		_, err := strconv.Atoi(s)
		fmt.Printf("%-8q %-8v %-9v %-13v %v\n", s, std.MatchString(s), test(dotnet, s), test(strict, s), err == nil)
	}
}
