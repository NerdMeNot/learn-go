package main

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/dlclark/regexp2/v2"
)

func main() {
	const pattern = `^(a+)+$`
	input := strings.Repeat("a", 40) + "!"

	std := regexp.MustCompile(pattern)
	fmt.Println("regexp:", std.MatchString(input))

	// No timeout set. We run the match in a goroutine so that
	// this program can give up waiting for it.
	re := regexp2.MustCompile(pattern)
	done := make(chan struct{})
	go func() {
		re.MatchString(input)
		close(done)
	}()
	select {
	case <-done:
		fmt.Println("regexp2 without a timeout: answered")
	case <-time.After(2 * time.Second):
		fmt.Println("regexp2 without a timeout: still going after 2 seconds")
	}

	// The same pattern with a timeout.
	re = regexp2.MustCompile(pattern)
	re.MatchTimeout = 200 * time.Millisecond
	ok, err := re.MatchString(input)
	fmt.Println("with a timeout:", ok, err)
	fmt.Println("is it ErrMatchTimeout?", errors.Is(err, regexp2.ErrMatchTimeout))

	// A caller who writes ok, _ := ... sees only the false.
	ok, _ = re.MatchString(input)
	fmt.Println("with the error thrown away:", ok)
}
