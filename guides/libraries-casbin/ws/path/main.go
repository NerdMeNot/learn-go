package main

import (
	"fmt"
	"log"
	"path"

	"github.com/casbin/casbin/v3"
	"github.com/casbin/casbin/v3/model"
)

const files = `
[request_definition]
r = sub, obj, act

[policy_definition]
p = sub, obj, act, eft

[policy_effect]
e = some(where (p.eft == allow)) && !some(where (p.eft == deny))

[matchers]
m = r.sub == p.sub && keyMatch(r.obj, p.obj) && r.act == p.act
`

func main() {
	m, err := model.NewModelFromString(files)
	if err != nil {
		log.Fatal(err)
	}
	e, err := casbin.NewEnforcer(m)
	if err != nil {
		log.Fatal(err)
	}
	e.AddPolicy("alice", "/files/*", "GET", "allow")
	e.AddPolicy("alice", "/files/secret/*", "GET", "deny")

	for _, p := range []string{
		"/files/notes.txt",
		"/files/secret/plan.txt",
		"/files//secret/plan.txt",
		"/files/./secret/plan.txt",
		"/files/x/../secret/plan.txt",
	} {
		raw, _ := e.Enforce("alice", p, "GET")
		cleaned, _ := e.Enforce("alice", path.Clean(p), "GET")
		fmt.Printf("%-30s as typed: %-5v after path.Clean: %v\n", p, raw, cleaned)
	}
}
