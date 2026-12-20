package main

import "fmt"

type ParseError struct {
	Line int
}

func (e *ParseError) Error() string {
	return fmt.Sprintf("parse error: %v", e) // e is an error: %v calls Error again
}

func main() {
	err := &ParseError{Line: 3}
	fmt.Println("line:", err.Line) // nothing has called Error yet
}
