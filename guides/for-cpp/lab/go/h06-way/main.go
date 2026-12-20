package main

import "fmt"

// The Go way: a name per signature; for optional settings, a struct whose zero
// value means "the default".
type GreetOpts struct {
	Greeting string // "" means "Hello"
}

func Greet(name string, o GreetOpts) string {
	if o.Greeting == "" {
		o.Greeting = "Hello"
	}
	return o.Greeting + ", " + name
}

func GreetTimes(times int) string { return fmt.Sprint("hi x", times) }

func main() {
	fmt.Println(Greet("ana", GreetOpts{}))
	fmt.Println(Greet("ana", GreetOpts{Greeting: "Hi"}))
	fmt.Println(GreetTimes(3))
}
