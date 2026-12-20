package main

// greeting is in a second file of the same package, so main.go can call it without an import.
func greeting(name string) string {
	return "Hello, " + name + "!"
}
