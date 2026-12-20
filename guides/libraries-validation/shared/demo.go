package main

import "fmt"

// The same five request bodies go to every version: one good signup and four bad ones.
var inputs = []string{
	`{"email":"ada@example.com","name":"Ada","age":36,"tags":["math","engines"]}`,
	`{"email":"ada-at-example.com","name":"","age":36}`,
	`{"email":"bob@example.com","name":"Bob"}`,
	`{"email":"cy@example.com","name":"Cy","age":200,"tags":["go",""]}`,
	`{"email":"di@example.com","name":"Di","age":"forty"}`,
}

// demo sends each body to check and prints what it said: "ok", or one line per problem.
func demo(check func(body []byte) []string) {
	for i, in := range inputs {
		fmt.Printf("%d %s\n", i+1, in)
		problems := check([]byte(in))
		if len(problems) == 0 {
			fmt.Println("  ok")
		}
		for _, p := range problems {
			fmt.Println("  -", p)
		}
	}
}
