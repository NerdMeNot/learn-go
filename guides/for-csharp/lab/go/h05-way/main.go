package main

import "fmt"

// The Go way: one name per function. The name says which shape it takes.
func square(side int) int             { return side * side }
func rect(width, height int) int      { return width * height }
func greet(name string) string        { return greetWith("Hello", name) }
func greetWith(g, name string) string { return g + ", " + name }

// Many optional settings: an options struct, whose zero value is the default.
type Options struct {
	Greeting string
	Shout    bool
}

func greetOpts(name string, o Options) string {
	g := o.Greeting
	if g == "" {
		g = "Hello"
	}
	s := g + ", " + name
	if o.Shout {
		s += "!"
	}
	return s
}

func main() {
	fmt.Println(greet("ana"))
	fmt.Println(greetWith("Hi", "ana"))
	fmt.Println(square(2), rect(2, 3))
	fmt.Println(greetOpts("ana", Options{}))
	fmt.Println(greetOpts("ana", Options{Greeting: "Hi", Shout: true}))
}
