package main

import (
	"bufio"
	"container/ring"
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"
)

func main() {
	// One type in the package: just New.
	fmt.Printf("ring.New:        %T\n", ring.New(3))
	// Several types: NewX for each.
	fmt.Printf("bufio.NewReader: %T\n", bufio.NewReader(strings.NewReader("hi")))
	fmt.Printf("bufio.NewWriter: %T\n", bufio.NewWriter(os.Stdout))
	fmt.Printf("strings.NewReplacer: %T\n", strings.NewReplacer("a", "b"))
	// Not every constructor is called New: time.Date makes a time.Time value.
	fmt.Printf("time.Date:       %T\n", time.Date(2026, 11, 29, 0, 0, 0, 0, time.UTC))
	// errors.New returns the error interface, holding an unexported type.
	fmt.Printf("errors.New:      %T\n", errors.New("boom"))

	// A constructor that can fail returns (T, error).
	req, err := http.NewRequestWithContext(context.Background(), "GET", "https://go.dev/", nil)
	fmt.Printf("request: %T %v, err: %v\n", req, req.URL, err)
	_, err = http.NewRequestWithContext(context.Background(), "BAD METHOD", "https://go.dev/", nil)
	fmt.Println("bad method:", err)
}
