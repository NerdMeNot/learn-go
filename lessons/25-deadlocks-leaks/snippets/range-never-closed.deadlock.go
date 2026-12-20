package main

import "fmt"

func main() {
	ch := make(chan int)
	go func() {
		for i := 1; i <= 3; i++ {
			ch <- i
		}
		// forgot: close(ch)
	}()
	for v := range ch { // ends only when ch is closed
		fmt.Println("got", v)
	}
	fmt.Println("done")
}
