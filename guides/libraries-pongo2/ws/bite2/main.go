package main

import (
	"fmt"
	"log"
	"testing/fstest"

	"github.com/flosch/pongo2/v8"
)

const notes = `## {{ title }}
{% for c in changes %}- {{ c }}
{% endfor %}`

func main() {
	ctx := pongo2.Context{
		"title": "v1.2.0 & friends",
		"changes": []string{
			"Fix panic on nil map & closed channel",
			`Return error instead of "<nil>" from Open`,
		},
	}

	set := pongo2.NewSet("notes", pongo2.NewFSLoader(fstest.MapFS{}))
	render(set, "as it comes", ctx)

	set = pongo2.NewSet("notes", pongo2.NewFSLoader(fstest.MapFS{}))
	set.SetAutoescape(false)
	render(set, "with SetAutoescape(false)", ctx)
}

func render(set *pongo2.TemplateSet, label string, ctx pongo2.Context) {
	tpl, err := set.FromString(notes)
	if err != nil {
		log.Fatal(err)
	}
	out, err := tpl.Execute(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("--- %s\n%s", label, out)
}
