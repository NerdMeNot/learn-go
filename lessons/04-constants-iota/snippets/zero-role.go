package main

import "fmt"

type Role int

const (
	Admin Role = iota
	Editor
	Viewer
)

func main() {
	var role Role // nobody has chosen one yet
	fmt.Println("is admin?", role == Admin)
}
