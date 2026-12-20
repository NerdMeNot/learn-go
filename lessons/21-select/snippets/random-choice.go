package main

import "fmt"

func main() {
	asha := make(chan string)
	ben := make(chan string)
	close(asha) // a closed channel is always ready to receive from
	close(ben)

	counts := map[string]int{}
	for range 10_000 {
		select {
		case <-asha:
			counts["Asha"]++
		case <-ben:
			counts["Ben"]++
		}
	}
	fmt.Println("Asha's case ran:", counts["Asha"])
	fmt.Println("Ben's case ran:", counts["Ben"])
}
