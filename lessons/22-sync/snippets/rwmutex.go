package main

import (
	"fmt"
	"sync"
)

func main() {
	var rw sync.RWMutex

	rw.RLock()
	fmt.Println("a second reader gets in:", rw.TryRLock())
	fmt.Println("a writer gets in:", rw.TryLock())
	rw.RUnlock()
	rw.RUnlock()

	rw.Lock()
	fmt.Println("with a writer in, a reader gets in:", rw.TryRLock())
	rw.Unlock()
	fmt.Println("after the writer, a reader gets in:", rw.TryRLock())
	rw.RUnlock()
}
