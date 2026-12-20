// Package greet builds greetings.
package greet

// Hello is exported: its name starts with a capital letter, so other packages can call it.
func Hello(name string) string {
	return "Hello, " + punctuate(name)
}

// punctuate is not exported: only code in package greet can call it.
func punctuate(name string) string {
	return name + "!"
}
