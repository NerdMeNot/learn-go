package main

import (
	"fmt"
	"time"

	"example.com/gv/bite4/fixed"
	"example.com/gv/bite4/fixed/generated"
)

func main() {
	c := &generated.ConverterImpl{}
	post := fixed.Post{Title: "Hello", CreatedAt: time.Date(2026, 12, 18, 9, 0, 0, 0, time.UTC)}
	fmt.Printf("%+v\n", c.Convert(post))
}
