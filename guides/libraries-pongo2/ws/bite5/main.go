package main

import (
	"fmt"
	"log"

	"github.com/flosch/pongo2/v8"
)

const src = `{{ "10"|add:5 }} / {{ "10" > "9" }} / {{ 4.25|floatformat:1 }}
`

func main() {
	tpl, err := pongo2.FromString(src)
	if err != nil {
		log.Fatal(err)
	}
	out, err := tpl.Execute(pongo2.Context{})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Print(out)
}
