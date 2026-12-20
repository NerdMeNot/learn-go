package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

var loads atomic.Int64

func loadUser(id string) string {
	loads.Add(1)
	return "user " + id
}

// users maps an id to a function that loads that user once, however many
// goroutines ask at the same time.
var users sync.Map // string -> func() string

func user(id string) string {
	f, ok := users.Load(id)
	if !ok {
		f, _ = users.LoadOrStore(id, sync.OnceValue(func() string { return loadUser(id) }))
	}
	return f.(func() string)()
}

func main() {
	var wg sync.WaitGroup
	for range 100 { // 100 goroutines ask for the same three users
		wg.Go(func() {
			for _, id := range []string{"ana", "bo", "cy"} {
				user(id)
			}
		})
	}
	wg.Wait()
	fmt.Println(user("bo"))
	fmt.Println("loads:", loads.Load())
}
