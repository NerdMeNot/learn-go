package main

import (
	"errors"
	"fmt"
)

type Contact struct {
	Name  string
	notes map[string]string
}

// NewContact checks its input and makes the map, which starts out nil.
func NewContact(name string) (Contact, error) {
	if name == "" {
		return Contact{}, errors.New("a contact needs a name")
	}
	return Contact{Name: name, notes: map[string]string{}}, nil
}

func main() {
	a, err := NewContact("Ana")
	a.notes["likes"] = "tea"
	fmt.Println(a.Name, a.notes, err)

	_, err = NewContact("")
	fmt.Println("err:", err)
}
