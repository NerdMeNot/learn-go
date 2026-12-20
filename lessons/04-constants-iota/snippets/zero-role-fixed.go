package main

import "fmt"

type Role int

const (
	NoRole Role = iota // 0 now means "not set"
	Admin
	Editor
	Viewer
)

func main() {
	var role Role // nobody has chosen one yet
	fmt.Println("is admin?", role == Admin)
}
