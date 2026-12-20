package main

import (
	"fmt"

	"example.com/gv/bite1/conv"
	"example.com/gv/bite1/conv/generated"
)

func main() {
	c := &generated.ConverterImpl{}
	in := conv.Input{Name: "Ada"}
	fmt.Printf("%+v\n", c.Convert(in))
}
