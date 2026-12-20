package main

import (
	"fmt"
	"log"

	"github.com/casbin/casbin/v3"
)

func main() {
	e, err := casbin.NewEnforcer("model.conf", "policy.csv")
	if err != nil {
		log.Fatal(err)
	}

	asks := [][3]string{
		{"bob", "report", "read"},
		{"bob", "report", "write"},
		{"alice", "report", "write"},
		{"alice", "report", "read"},
		{"carol", "report", "read"},
	}
	for _, a := range asks {
		ok, err := e.Enforce(a[0], a[1], a[2])
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("%-5s %-5s %-6s %v\n", a[0], a[2], a[1], ok)
	}

	_, rules, _ := e.EnforceEx("alice", "report", "read")
	fmt.Println("alice can read because of:", rules)

	roles, _ := e.GetImplicitRolesForUser("alice")
	fmt.Println("alice's roles, direct and inherited:", roles)

	ok, err := e.Enforce("alice", "report")
	fmt.Println("a question with a missing part:", ok, err)
}
