package main

import (
	"fmt"
	"log"
	"runtime"

	"github.com/cloudwego/frugal"
)

// The struct tags are the schema: field number, requiredness, Thrift type.
type Order struct {
	ID    int64    `frugal:"1,default,i64"`
	Item  string   `frugal:"2,default,string"`
	Extra []string `frugal:"3,default,list<string>"`
}

func main() {
	fmt.Println(runtime.Version(), runtime.GOOS, runtime.GOARCH)

	in := &Order{ID: 42, Item: "tea", Extra: []string{"milk"}}
	buf := make([]byte, frugal.EncodedSize(in))
	n, err := frugal.EncodeObject(buf, nil, in)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%d bytes: % x\n", n, buf[:n])

	out := &Order{}
	if _, err := frugal.DecodeObject(buf[:n], out); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%+v\n", *out)
}
