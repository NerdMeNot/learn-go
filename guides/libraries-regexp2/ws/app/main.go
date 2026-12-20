package main

import (
	"fmt"
	"regexp"

	"github.com/dlclark/regexp2/v2"
)

// match reports whether s matches re. The only error a match should
// return is a timeout, and we haven't set one, so we just stop.
func match(re *regexp2.Regexp, s string) bool {
	ok, err := re.MatchString(s)
	if err != nil {
		panic(err)
	}
	return ok
}

func main() {
	// 1. What the standard library says about a lookahead.
	_, err := regexp.Compile(`^(?=.*\d).{8,}$`)
	fmt.Println("regexp:", err)

	// 2. A password rule: eight or more characters, with a digit
	// and a capital letter somewhere in them.
	rule := regexp2.MustCompile(`^(?=.*\d)(?=.*[A-Z]).{8,}$`)
	for _, pw := range []string{"hunter2", "correcthorse", "Correcthorse9"} {
		fmt.Printf("%-15q %v\n", pw, match(rule, pw))
	}

	// 3. Find every word that was typed twice in a row.
	twice := regexp2.MustCompile(`\b(\w+)\s+\1\b`)
	m, _ := twice.FindStringMatch("Paris in the the spring, and and then some")
	for m != nil {
		fmt.Printf("%q, the word is %q\n", m.String(), m.Groups()[1].String())
		m, _ = twice.FindNextMatch(m)
	}

	// 4. Put commas in a number: a lookbehind and a lookahead,
	// and nothing between them.
	commas := regexp2.MustCompile(`(?<=\d)(?=(?:\d{3})+$)`)
	for _, n := range []string{"1234567", "1234", "999"} {
		out, _ := commas.Replace(n, ",", -1, -1)
		fmt.Println(n, "->", out)
	}
}
