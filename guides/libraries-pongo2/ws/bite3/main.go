package main

import (
	"fmt"
	"log"

	"github.com/flosch/pongo2/v8"
)

type Product struct {
	Name  string
	Price float64
}

func main() {
	tpl, err := pongo2.FromString(
		`{% for p in products %}{{ forloop.counter }}/{{ forloop.Counter }}: {{ p.Name }} costs {{ p.price }} / {{ p.Price }}
{% endfor %}Total: {{ totl }}.
`)
	if err != nil {
		log.Fatal(err)
	}
	out, err := tpl.Execute(pongo2.Context{
		"products": []Product{{"Widget", 4.5}, {"Gadget", 12}},
		"total":    16.5,
	})
	fmt.Print(out)
	fmt.Println("error:", err)
}
