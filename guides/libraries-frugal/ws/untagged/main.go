package main

import (
	"fmt"

	"github.com/cloudwego/frugal"
)

type Order struct {
	ID    int64  `frugal:"1,default,i64"`
	Item  string `frugal:"2,default,string"`
	Notes string // added on Friday afternoon
}

func main() {
	in := &Order{ID: 42, Item: "tea", Notes: "nut allergy!"}
	buf := make([]byte, frugal.EncodedSize(in))
	_, encErr := frugal.EncodeObject(buf, nil, in)

	out := &Order{}
	_, decErr := frugal.DecodeObject(buf, out)

	fmt.Println("errors:", encErr, decErr)
	fmt.Printf("sent: %+v\n", *in)
	fmt.Printf("got:  %+v\n", *out)
}
