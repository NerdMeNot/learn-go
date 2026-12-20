package main

import (
	"fmt"

	"example.com/gv/bite3/lenient"
	"example.com/gv/bite3/lenient/generated"
)

func main() {
	c := &generated.ConverterImpl{}
	empty := ""
	people := []lenient.Profile{
		{Name: "Ada", Nickname: nil},
		{Name: "Grace", Nickname: &empty},
	}
	for _, p := range people {
		fmt.Printf("%-6s nickname set: %-5v view: %q\n", p.Name, p.Nickname != nil, c.Convert(p).Nickname)
	}
}
