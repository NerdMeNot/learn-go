package main

import (
	"fmt"
	"math/rand"
	"strings"

	"github.com/sahilm/fuzzy"
)

// inOrder is the plain definition of a fuzzy match: the pattern's letters
// appear in the string in the same order, ignoring case.
func inOrder(pattern, s string) bool {
	want := []rune(strings.ToLower(pattern))
	next := 0
	for _, c := range strings.ToLower(s) {
		if next < len(want) && c == want[next] {
			next++
		}
	}
	return next == len(want)
}

func main() {
	rng := rand.New(rand.NewSource(1))
	letters := []rune("abAB_/. ")
	random := func(n int) string {
		b := make([]rune, n)
		for i := range b {
			b[i] = letters[rng.Intn(len(letters))]
		}
		return string(b)
	}

	const tries = 200000
	missed, invented := 0, 0
	for range tries {
		pattern, s := random(1+rng.Intn(4)), random(1+rng.Intn(9))
		got := len(fuzzy.Find(pattern, []string{s})) == 1
		want := inOrder(pattern, s)
		if want && !got {
			missed++
		}
		if got && !want {
			invented++
		}
	}
	fmt.Println("random pairs:", tries)
	fmt.Println("in order but not found:", missed)
	fmt.Println("found but not in order:", invented)
}
