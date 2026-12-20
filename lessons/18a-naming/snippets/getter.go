package main

import (
	"errors"
	"fmt"
)

type Account struct {
	owner string
}

func (a *Account) Owner() string { return a.owner }

func (a *Account) SetOwner(name string) error {
	if name == "" {
		return errors.New("owner can't be empty")
	}
	a.owner = name
	return nil
}

func main() {
	a := &Account{}
	fmt.Println(a.SetOwner(""))
	fmt.Println(a.SetOwner("Ana"))
	fmt.Println(a.Owner())
}
