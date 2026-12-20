package main

import (
	"fmt"
	"html/template"
	"log"
	"os"

	"github.com/flosch/pongo2/v8"
)

const (
	pongoSrc = `<a href="{{ url }}">profile</a>
<script>var name = "{{ name }}";</script>
<script>var name = "{{ name|escapejs }}";</script>
`
	stdSrc = `<a href="{{ .URL }}">profile</a>
<script>var name = "{{ .Name }}";</script>
`
	url  = "javascript:alert(document.cookie)"
	name = `Ada "the first" O'Neil`
)

func main() {
	tpl, err := pongo2.FromString(pongoSrc)
	if err != nil {
		log.Fatal(err)
	}
	out, err := tpl.Execute(pongo2.Context{"url": url, "name": name})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("pongo2:")
	fmt.Print(out)

	std := template.Must(template.New("page").Parse(stdSrc))
	fmt.Println("html/template:")
	if err := std.Execute(os.Stdout, map[string]string{"URL": url, "Name": name}); err != nil {
		log.Fatal(err)
	}
}
