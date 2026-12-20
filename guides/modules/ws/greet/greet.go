// Package greet is a module of its own, next to the app, and not published anywhere.
package greet

// Hello returns a greeting.
func Hello(name string) string {
	return "Hello, " + name + "!"
}
