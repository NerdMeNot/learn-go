package main

import "fmt"

func main() {
	d := NewDirectory()
	d.Add(User{Name: "ada"})
	d.Add(User{Name: "grace"})

	fmt.Println("ada:", d.Logins("ada"))
	fmt.Println("grace:", d.Logins("grace"))
}
