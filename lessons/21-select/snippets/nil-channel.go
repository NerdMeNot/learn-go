package main

import "fmt"

// texts sends n messages and then closes.
func texts(n int) <-chan string {
	ch := make(chan string)
	go func() {
		for range n {
			ch <- "hi"
		}
		close(ch)
	}()
	return ch
}

func main() {
	asha, ben := texts(3), texts(2)
	read := 0
	for asha != nil || ben != nil {
		select {
		case _, ok := <-asha:
			if !ok {
				asha = nil // this case can never be chosen again
				continue
			}
			read++
		case _, ok := <-ben:
			if !ok {
				ben = nil
				continue
			}
			read++
		}
	}
	fmt.Println("messages read:", read)
}
