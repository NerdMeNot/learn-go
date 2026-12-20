package main

import "fmt"

type user struct {
	userId int
}

func (u user) Show() { fmt.Println(u.userId) }

func (usr *user) Rename() {}

func main() {
	u := user{userId: 7}
	u.Show()
}
