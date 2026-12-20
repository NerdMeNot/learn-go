package main

import "fmt"

// process prints the fourth byte of data. The deferred calls run when it
// returns, last registered first, whether it returns normally or panics.
func process(name string, data []byte) (err error) {
	fmt.Println("open", name)
	defer fmt.Println("close", name)

	fmt.Println("lock")
	defer fmt.Println("unlock")

	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("process %s: recovered: %v", name, r)
		}
	}()

	fmt.Println("fourth byte:", data[3]) // panics if data is too short
	return nil
}

func main() {
	fmt.Println("result:", process("good.gif", []byte("GIF89a")))
	fmt.Println("result:", process("bad.gif", []byte("GI")))
}
