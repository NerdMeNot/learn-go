package main

import (
	"fmt"
	"log"

	"github.com/casbin/casbin/v3"
	"github.com/casbin/casbin/v3/model"
	defaultrolemanager "github.com/casbin/casbin/v3/rbac/default-role-manager"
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

// canRead builds "user" -> role1 -> role2 -> ... -> roleN, where only roleN
// may read, and asks whether the user can.
func canRead(n, maxLevel int) bool {
	m, err := model.NewModelFromString(rbac)
	if err != nil {
		log.Fatal(err)
	}
	e, err := casbin.NewEnforcer(m)
	if err != nil {
		log.Fatal(err)
	}
	if maxLevel > 0 {
		e.SetRoleManager(defaultrolemanager.NewRoleManagerImpl(maxLevel))
		if err := e.BuildRoleLinks(); err != nil {
			log.Fatal(err)
		}
	}

	e.AddPolicy(fmt.Sprintf("role%d", n), "report", "read")
	prev := "user"
	for i := 1; i <= n; i++ {
		next := fmt.Sprintf("role%d", i)
		e.AddGroupingPolicy(prev, next)
		prev = next
	}
	ok, err := e.Enforce("user", "report", "read")
	if err != nil {
		log.Fatal(err)
	}
	return ok
}

func main() {
	for _, n := range []int{9, 10, 11, 12} {
		fmt.Printf("user is %2d roles away from the permission: %v\n", n, canRead(n, 0))
	}
	fmt.Println("after SetRoleManager with a limit of 20:")
	for _, n := range []int{11, 12} {
		fmt.Printf("user is %2d roles away from the permission: %v\n", n, canRead(n, 20))
	}
}
