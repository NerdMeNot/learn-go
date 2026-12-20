package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/casbin/casbin/v3"
)

func load(model, policy string) *casbin.Enforcer {
	e, err := casbin.NewEnforcer(model, policy)
	if err != nil {
		log.Fatal(err)
	}
	return e
}

func canWrite(e *casbin.Enforcer, who string) bool {
	ok, err := e.Enforce(who, "report", "write")
	if err != nil {
		log.Fatal(err)
	}
	return ok
}

func main() {
	// Work on a copy, so the program can be run again.
	dir, err := os.MkdirTemp("", "casbin")
	if err != nil {
		log.Fatal(err)
	}
	defer os.RemoveAll(dir)
	for _, name := range []string{"model.conf", "policy.csv"} {
		data, err := os.ReadFile(name)
		if err != nil {
			log.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
			log.Fatal(err)
		}
	}
	model, policy := filepath.Join(dir, "model.conf"), filepath.Join(dir, "policy.csv")

	e := load(model, policy)
	added, err := e.AddGroupingPolicy("dave", "editor")
	fmt.Println("make dave an editor:", added, err)
	fmt.Println("dave can write, in this process:", canWrite(e, "dave"))
	fmt.Println("dave can write, after a restart:", canWrite(load(model, policy), "dave"))

	fmt.Println("SavePolicy:", e.SavePolicy())
	fmt.Println("dave can write, after a restart:", canWrite(load(model, policy), "dave"))

	saved, _ := os.ReadFile(policy)
	fmt.Printf("\npolicy.csv now:\n%s", saved)
}
