package main

import "fmt"

// numbers sends 1..n, then closes its output.
func numbers(n int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for i := 1; i <= n; i++ {
			out <- i
		}
	}()
	return out
}

// squares receives until in is closed, sends each square, then closes its output.
func squares(in <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for v := range in {
			out <- v * v
		}
	}()
	return out
}

func main() {
	for sq := range squares(numbers(5)) {
		fmt.Println("square:", sq)
	}
	fmt.Println("every stage closed its output, so every loop ended")
}
