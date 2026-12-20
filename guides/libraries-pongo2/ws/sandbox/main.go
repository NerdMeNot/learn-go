package main

import (
	"fmt"
	"log"
	"testing/fstest"

	"github.com/flosch/pongo2/v8"
)

type User struct {
	Name    string
	deleted bool
}

func (u *User) Delete() string {
	u.deleted = true
	return "deleted"
}

func main() {
	set := pongo2.NewSet("untrusted", pongo2.NewFSLoader(fstest.MapFS{}))
	for _, ban := range []string{"include", "import", "ssi", "extends"} {
		if err := set.BanTag(ban); err != nil {
			log.Fatal(err)
		}
	}
	if err := set.BanMethodCalls(); err != nil {
		log.Fatal(err)
	}
	if err := set.SetLimits(pongo2.Limits{MaxSteps: 10000, MaxOutputBytes: 10000}); err != nil {
		log.Fatal(err)
	}

	user := &User{Name: "Ana"}
	templates := []string{
		`Dear {{ user.Name }}, your order shipped.`,
		`{% include "/etc/passwd" %}`,
		`{{ user.Delete }}`,
		`{% for i in range(1000) %}{% for j in range(1000) %}x{% endfor %}{% endfor %}`,
	}
	for _, src := range templates {
		fmt.Printf("template: %s\n", src)
		tpl, err := set.FromString(src)
		if err != nil {
			fmt.Printf("  compile error: %v\n", err)
			continue
		}
		out, err := tpl.Execute(pongo2.Context{"user": user})
		if err != nil {
			fmt.Printf("  render error: %v\n", err)
			continue
		}
		fmt.Printf("  output: %s\n", out)
	}
	fmt.Println("user deleted?", user.deleted)
}
