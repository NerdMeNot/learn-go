package main

import (
	"fmt"
	"sync"
)

type Config struct {
	Host string
	Port int
}

func main() {
	cfg := Config{"localhost", 8080}
	var wg sync.WaitGroup
	wg.Go(func() {
		cfg = Config{"example.com", 443} // replaces every field
	})
	fmt.Println("port:", cfg.Port) // reads one of them
	wg.Wait()
}
