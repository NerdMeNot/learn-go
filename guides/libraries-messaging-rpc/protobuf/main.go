// Protocol Buffers with google.golang.org/protobuf: the generated GreetRequest
// type, its binary encoding, its JSON form, and how to compare two messages.
package main

import (
	"fmt"

	"example.com/rpc/gen/greetv1"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

func main() {
	req := &greetv1.GreetRequest{Name: "Ada"}

	wire, err := proto.Marshal(req)
	if err != nil {
		panic(err)
	}
	fmt.Printf("binary: %d bytes % x\n", len(wire), wire)

	js, err := protojson.Marshal(req)
	if err != nil {
		panic(err)
	}
	fmt.Printf("json:   %s\n", js)

	var back greetv1.GreetRequest
	if err := proto.Unmarshal(wire, &back); err != nil {
		panic(err)
	}
	fmt.Println("decoded:", back.GetName())
	fmt.Println("same pointer (==):", req == &back)
	fmt.Println("proto.Equal:      ", proto.Equal(req, &back))

	// Zero values are not sent: an empty name and no name are the same bytes.
	empty, _ := proto.Marshal(&greetv1.GreetRequest{Name: ""})
	fmt.Printf("empty name: %d bytes\n", len(empty))

	// A getter on a nil message returns the zero value instead of panicking.
	var missing *greetv1.GreetRequest
	fmt.Printf("nil message GetName: %q\n", missing.GetName())
}
