// The Go way: an options struct, whose zero values stand for "the default".
package main

import "fmt"

type GreetOpts struct {
	Greeting string
	Excited  bool
}

func greet(name string, o GreetOpts) string {
	if o.Greeting == "" {
		o.Greeting = "Hello"
	}
	s := o.Greeting + ", " + name
	if o.Excited {
		s += "!"
	}
	return s
}

func main() {
	fmt.Println(greet("ana", GreetOpts{}))
	fmt.Println(greet("bo", GreetOpts{Excited: true}))
}
