// hoard takes 10 MB at a time and never gives any of it back.
package main

import "fmt"

func main() {
	defer fmt.Println("deferred: cleaning up, as promised")
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("recovered from:", r)
		}
	}()

	var hoard [][]byte
	for mb := 10; mb <= 1000; mb += 10 {
		chunk := make([]byte, 10<<20)
		for i := range chunk {
			chunk[i] = 1 // write to it, so the memory is really ours
		}
		hoard = append(hoard, chunk)
		fmt.Printf("holding %d MB\n", mb)
	}
	fmt.Println("got to the end with", len(hoard), "chunks")
}
