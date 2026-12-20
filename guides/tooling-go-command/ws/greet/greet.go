// Package greet is a module of its own, not published anywhere.
package greet

// Hello returns a greeting for name.
func Hello(name string) string {
	return "Hello from the local copy, " + name
}
