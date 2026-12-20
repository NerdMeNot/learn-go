package main

import "fmt"

type NotFound struct{ Name string }

func (e *NotFound) Error() string { return e.Name + " not found" }

func find(name string) error {
	var err *NotFound
	if name != "ana" {
		err = &NotFound{Name: name}
	}
	return err // always a non-nil error, even when err is nil
}

func main() {
	if err := find("ana"); err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println("found")
}
