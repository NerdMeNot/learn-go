package main

import "fmt"

type Account struct {
	owner string
}

func (self *Account) Owner() string { return self.owner }

func (this *Account) SetOwner(name string) { this.owner = name }

func main() {
	a := &Account{}
	a.SetOwner("Ana")
	fmt.Println("owner:", a.Owner())
}
