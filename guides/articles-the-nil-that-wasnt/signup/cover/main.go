package main

import "fmt"

type ValidationError struct{ Message string }

func (e *ValidationError) Error() string {
	return e.Message
}

func main() {
	var problem *ValidationError // nil
	var err error = problem

	fmt.Println("asking fmt to print it:")
	fmt.Println(err)

	fmt.Println("calling Error() ourselves:")
	fmt.Println(err.Error())
}
