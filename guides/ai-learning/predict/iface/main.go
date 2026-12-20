package main

import "fmt"

type MyErr struct{}

func (*MyErr) Error() string { return "my error" }

func find() error {
	var e *MyErr // no error happened, so e stays nil
	return e
}

func main() {
	err := find()
	fmt.Println(err == nil)
}
