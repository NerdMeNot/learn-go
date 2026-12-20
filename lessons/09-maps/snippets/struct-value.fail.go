package main

import "fmt"

type Player struct {
	Score int
}

func main() {
	players := map[string]Player{"ana": {Score: 30}}
	players["ana"].Score += 10
	fmt.Println(players)
}
