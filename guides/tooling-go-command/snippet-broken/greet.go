// Package greet makes greetings. This copy does not compile, on purpose.
package greet

// Hello returns a greeting for name.
func Hello(name string) string {
	greeting := "Hello, "
	return "Hello, " + len(name)
}
