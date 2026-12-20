package main

import (
	"fmt"
	"sync/atomic"
)

type Config struct{ Port int }
type Limits struct{ Max int }

func main() {
	var current atomic.Pointer[Config]
	current.Store(&Config{Port: 8080})
	current.Store(&Limits{Max: 10})
	fmt.Println(current.Load().Port)
}
