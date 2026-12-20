package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

type Config struct {
	Limits map[string]int
}

var current atomic.Pointer[Config]

func main() {
	current.Store(&Config{Limits: map[string]int{"api": 100}})
	var wg sync.WaitGroup
	wg.Go(func() { // a reader
		for range 100 {
			_ = current.Load().Limits["api"]
		}
	})
	wg.Go(func() { // a writer that changes the published Config in place
		cfg := current.Load()
		cfg.Limits["api"] = 200
	})
	wg.Wait()
	fmt.Println("api limit:", current.Load().Limits["api"])
}
