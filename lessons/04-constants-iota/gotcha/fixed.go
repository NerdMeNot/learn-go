package main

import "fmt"

type Role int

const (
	NoRole Role = iota // the zero value means "not set", never a real role
	Admin
	Editor
	Viewer
)

type User struct {
	Name string
	Role Role
}

func main() {
	u := User{Name: "guest"} // the role is set later, after sign-up
	if u.Role == Admin {
		fmt.Println(u.Name, "can delete everything")
	} else {
		fmt.Println(u.Name, "has limited access")
	}
}
