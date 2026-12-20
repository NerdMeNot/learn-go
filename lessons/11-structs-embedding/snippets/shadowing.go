package main

import "fmt"

type Base struct {
	ID   int
	Name string
}

type Product struct {
	Base
	Name string // shadows Base.Name
}

func main() {
	p := Product{Base: Base{ID: 7, Name: "base name"}, Name: "Teapot"}
	fmt.Println("p.ID:", p.ID)
	fmt.Println("p.Name:", p.Name)
	fmt.Println("p.Base.Name:", p.Base.Name)
}
