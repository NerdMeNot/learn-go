package main

import "fmt"

func main() {
	d := NewDirectory()
	d.Add(User{Name: "ada"})
	d.Add(User{Name: "grace"})

	d.Login("ada")
	d.Login("ada")
	d.Login("grace")
	d.Login("linus") // not added beforehand

	fmt.Println("ada:", d.Logins("ada"))
	fmt.Println("grace:", d.Logins("grace"))
	fmt.Println("linus:", d.Logins("linus"))
}
