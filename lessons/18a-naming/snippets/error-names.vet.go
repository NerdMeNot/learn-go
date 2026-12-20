package main

import (
	"errors"
	"fmt"
)

var NotFound = errors.New("not found") // a sentinel error: its name should start with Err

// A type that implements error: the convention is a name ending in Error.
type ParseError struct {
	Line int
}

func (e *ParseError) Error() string { return fmt.Sprintf("line %d: syntax error", e.Line) }

func main() {
	var err error = &ParseError{Line: 3}
	fmt.Println(NotFound, "|", err)
}
