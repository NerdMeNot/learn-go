package main

import "fmt"

type Player struct {
	Score int
}

func main() {
	players := map[string]Player{"ana": {Score: 30}}

	// Copy the value out, change the copy, store it back.
	p := players["ana"]
	p.Score += 10
	players["ana"] = p
	fmt.Println("value:", players["ana"].Score)

	// Or store pointers, and change the struct through one.
	byPtr := map[string]*Player{"ana": {Score: 30}}
	byPtr["ana"].Score += 10
	fmt.Println("pointer:", byPtr["ana"].Score)
}
