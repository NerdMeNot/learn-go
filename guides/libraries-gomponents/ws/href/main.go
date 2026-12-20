package main

import (
	"fmt"
	"html/template"
	"os"

	. "maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
)

func main() {
	site := `javascript:alert(document.cookie)`

	fmt.Println("gomponents:   ", A(Href(site), Text("my site")))

	t := template.Must(template.New("t").Parse(`<a href="{{.}}">my site</a>` + "\n"))
	fmt.Print("html/template: ")
	if err := t.Execute(os.Stdout, site); err != nil {
		fmt.Println(err)
	}
}
