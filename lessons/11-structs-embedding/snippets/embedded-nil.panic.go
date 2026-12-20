package main

import "fmt"

type Config struct {
	Port int
}

type Server struct {
	*Config // an embedded pointer: nil until set
	Name    string
}

func main() {
	s := Server{Name: "api"}
	fmt.Println("name:", s.Name)
	fmt.Println("port:", s.Port)
}
