package main

import (
	"fmt"

	"github.com/cloudwego/frugal"
)

type Stock struct {
	Count uint32 `frugal:"1,default,i32"`
}

func main() {
	_, err := frugal.EncodeObject(make([]byte, 64), nil, &Stock{Count: 3})
	fmt.Println("EncodeObject:", err)

	defer func() { fmt.Println("EncodedSize panicked:", recover()) }()
	frugal.EncodedSize(&Stock{Count: 3})
}
