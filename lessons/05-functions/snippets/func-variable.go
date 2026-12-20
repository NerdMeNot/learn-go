package main

import "fmt"

func shout(word string) string {
	return word + "!"
}

func main() {
	say := shout // no parentheses, so nothing is called yet
	fmt.Println(say("hello"))
}
