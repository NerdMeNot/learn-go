package main

import "fmt"

type LoanError struct{ Title string }

func (e *LoanError) Error() string { return e.Title + " is on loan" }

// check looks like it returns nil when the book is free. It returns a nil
// *LoanError inside a non-nil error.
func check(title string) error {
	var loan *LoanError
	if title == "Dune" {
		loan = &LoanError{Title: title}
	}
	return loan
}

func main() {
	err := check("Emma") // Emma is free
	fmt.Println("err == nil:", err == nil)
	fmt.Printf("err holds: %T, %v\n", err, err)
}
