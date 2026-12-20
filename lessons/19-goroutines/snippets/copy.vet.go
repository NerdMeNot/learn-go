package main

import (
	"fmt"
	"sync"
)

func work(id int, wg sync.WaitGroup) { // wg is a copy
	defer wg.Done() // lowers the copy's counter, not main's
	fmt.Println("worker", id, "done")
}

func main() {
	var wg sync.WaitGroup
	wg.Add(1)
	work(1, wg)
	fmt.Println("main's counter is still 1; wg.Wait() here would block forever")
}
