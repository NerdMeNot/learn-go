package main

import (
	"fmt"
	"strings"

	"github.com/cloudwego/frugal"
)

type Order struct {
	Name string `frugal:"1,default,string"`
	Fast string `frugal:"2,default,string,nocopy"`
}

func encode(buf []byte, word string) []byte {
	o := &Order{Name: word, Fast: word}
	n, err := frugal.EncodeObject(buf, nil, o)
	if err != nil {
		panic(err)
	}
	return buf[:n]
}

func main() {
	buf := make([]byte, 64) // one buffer, used again and again

	first := &Order{}
	if _, err := frugal.DecodeObject(encode(buf, "alice"), first); err != nil {
		panic(err)
	}
	fmt.Println("before:", first.Name, first.Fast)

	encode(buf, strings.ToUpper("bob!!")) // the next message arrives
	fmt.Println("after: ", first.Name, first.Fast)
}
