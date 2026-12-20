package main

import (
	"fmt"
	"log"

	"github.com/casbin/casbin/v3"
	"github.com/casbin/casbin/v3/model"
)

const rbac = `
[request_definition]
r = sub, obj, act

[policy_definition]
p = sub, obj, act

[role_definition]
g = _, _

[policy_effect]
e = some(where (p.eft == allow))

[matchers]
m = g(r.sub, p.sub) && r.obj == p.obj && r.act == p.act
`

func newEnforcer(admin, alice string) *casbin.Enforcer {
	m, err := model.NewModelFromString(rbac)
	if err != nil {
		log.Fatal(err)
	}
	e, err := casbin.NewEnforcer(m)
	if err != nil {
		log.Fatal(err)
	}
	e.AddPolicy(admin, "users", "delete") // the admin role may delete users
	e.AddGroupingPolicy(alice, admin)     // alice is an admin
	return e
}

func main() {
	plain := newEnforcer("admin", "alice")
	fmt.Println("plain names")
	for _, who := range []string{"alice", "admin", "mallory"} {
		ok, _ := plain.Enforce(who, "users", "delete")
		fmt.Printf("  %-8s may delete users: %v\n", who, ok)
	}

	role := casbin.TypedName("role", "admin")
	typed := newEnforcer(role, casbin.TypedName("user", "alice"))
	fmt.Println("typed names:", role, casbin.TypedName("user", "alice"))
	for _, who := range []string{"alice", "admin", "mallory"} {
		ok, _ := typed.Enforce(casbin.TypedName("user", who), "users", "delete")
		fmt.Printf("  %-8s may delete users: %v\n", who, ok)
	}
}
