package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

// Config is never changed once it is published: a reload builds a new one.
type Config struct {
	Version int
	Limits  map[string]int
}

var current atomic.Pointer[Config]

func reload(version int) {
	limits := map[string]int{"api": version * 100, "upload": version * 10}
	current.Store(&Config{Version: version, Limits: limits}) // readers see all of it, or none
}

func main() {
	reload(1)
	var mixed atomic.Int64
	var wg sync.WaitGroup
	for range 4 { // four readers, as request handlers would be
		wg.Go(func() {
			for range 10_000 {
				cfg := current.Load() // one Config, consistent, whatever happens meanwhile
				if cfg.Limits["api"] != cfg.Version*100 || cfg.Limits["upload"] != cfg.Version*10 {
					mixed.Add(1)
				}
			}
		})
	}
	wg.Go(func() { // one writer, reloading four times
		for v := 2; v <= 5; v++ {
			reload(v)
		}
	})
	wg.Wait()
	fmt.Println("version now:", current.Load().Version)
	fmt.Println("reads that saw a mix of two configs:", mixed.Load())
}
