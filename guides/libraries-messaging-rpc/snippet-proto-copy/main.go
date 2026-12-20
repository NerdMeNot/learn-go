// A message copied by value, the way a plain struct is copied: it compiles and
// runs, and go vet reports it.
package main

import (
	"fmt"

	"example.com/rpc/gen/greetv1"
)

func rename(req greetv1.GreetRequest, name string) *greetv1.GreetRequest {
	req.Name = name
	return &req
}

func main() {
	a := &greetv1.GreetRequest{Name: "Ada"}
	b := rename(*a, "Grace")
	fmt.Println(a.GetName(), b.GetName())
}
