package main

import (
	"fmt"
	"log"

	"github.com/flosch/pongo2/v8"
)

type Entry struct {
	Name    string
	Message string
	Admin   bool
}

const page = `<h1>{{ title|title }}</h1>
<ul>
{% for e in entries %}  <li>{{ forloop.Counter }}. {{ e.Name }}{% if e.Admin %} (admin){% endif %} says: {{ e.Message|truncatechars:26 }}</li>
{% empty %}  <li>nobody yet</li>
{% endfor %}</ul>
`

func main() {
	tpl, err := pongo2.FromString(page)
	if err != nil {
		log.Fatal(err)
	}

	out, err := tpl.Execute(pongo2.Context{
		"title": "guestbook for the launch party",
		"entries": []Entry{
			{Name: "Ana", Message: "Loved the talk, thank you!", Admin: true},
			{Name: "<Mallory>", Message: `<script>alert("hi")</script>`},
			{Name: "Tom", Message: "Tom & Jerry"},
		},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Print(out)

	out, err = tpl.Execute(pongo2.Context{"title": "guestbook", "entries": []Entry{}})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Print(out)
}
