package main

import (
	"fmt"
	"sync"
)

func main() {
	var sessions sync.Map // ready to use; any keys and values

	var wg sync.WaitGroup
	for i := range 5 {
		wg.Go(func() {
			// LoadOrStore: keep the first value stored for a key, and say whether it was there.
			sessions.LoadOrStore("user-7", fmt.Sprint("session from goroutine ", i))
		})
	}
	wg.Wait()

	v, ok := sessions.Load("user-7")
	fmt.Println("found:", ok, "a string:", v.(string) != "")
	n := 0
	sessions.Range(func(k, v any) bool { n++; return true })
	fmt.Println("entries:", n)

	sessions.Store("user-8", 42) // keys and values are of type any: nothing checks them
	v, _ = sessions.Load("user-8")
	_, isString := v.(string)
	fmt.Println("user-8 holds a string:", isString)
}
