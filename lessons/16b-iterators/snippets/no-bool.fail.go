package main

import "fmt"

// yield returns nothing here, so the loop has no way to say "stop".
func countTo3(yield func(int)) {
	for i := 1; i <= 3; i++ {
		yield(i)
	}
}

func main() {
	for i := range countTo3 {
		fmt.Println(i)
	}
}
