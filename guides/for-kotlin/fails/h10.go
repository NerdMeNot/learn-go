// The Kotlin habit: a parameter with a default value, and named arguments.
package main

import "fmt"

func greet(name string, greeting string, excited bool) string {
	s := greeting + ", " + name
	if excited {
		s += "!"
	}
	return s
}

func main() {
	fmt.Println(greet("ana"))
}
