package main

import (
	"fmt"
	"log"

	"github.com/valyala/fastjson"
)

func main() {
	var p fastjson.Parser

	v, err := p.Parse(`{"user":"alice","role":"admin"}`)
	if err != nil {
		log.Fatal(err)
	}
	user := v.GetStringBytes("user")         // points into the parser's buffer
	safe := string(v.GetStringBytes("user")) // a copy
	fmt.Printf("request 1:           user=%s role=%s\n", user, v.GetStringBytes("role"))

	if _, err := p.Parse(`{"user":"bob","role":"guest"}`); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("request 1, later on: user=%s role=%s\n", user, v.GetStringBytes("role"))
	fmt.Println("the copy:           ", safe)
}
