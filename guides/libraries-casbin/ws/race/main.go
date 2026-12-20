package main

import (
	"fmt"
	"os"
	"sync"

	"github.com/casbin/casbin/v3"
)

type enforcer interface {
	Enforce(rvals ...interface{}) (bool, error)
	AddGroupingPolicy(params ...interface{}) (bool, error)
}

func main() {
	var e enforcer
	var err error
	if len(os.Args) > 1 && os.Args[1] == "synced" {
		e, err = casbin.NewSyncedEnforcer("model.conf", "policy.csv")
	} else {
		e, err = casbin.NewEnforcer("model.conf", "policy.csv")
	}
	if err != nil {
		panic(err)
	}

	var wg sync.WaitGroup
	wg.Add(2)
	go func() { // a request handler, asking all day
		defer wg.Done()
		for i := 0; i < 20000; i++ {
			e.Enforce("alice", "report", "read")
		}
	}()
	go func() { // an admin page, adding people
		defer wg.Done()
		for i := 0; i < 20000; i++ {
			e.AddGroupingPolicy(fmt.Sprintf("user%d", i), "viewer")
		}
	}()
	wg.Wait()
	fmt.Println("finished without a problem")
}
