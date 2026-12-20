// Two messages with the same fields, compared with == as one would compare
// two plain structs.
package main

import (
	"fmt"

	"example.com/rpc/gen/greetv1"
)

func main() {
	a := &greetv1.GreetRequest{Name: "Ada"}
	b := &greetv1.GreetRequest{Name: "Ada"}
	fmt.Println(*a == *b)
}
