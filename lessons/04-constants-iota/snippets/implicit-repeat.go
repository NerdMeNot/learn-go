package main

import "fmt"

const (
	Low    = iota // 0
	Medium        // 1
	High   = 10   // an explicit value in the middle
	Urgent        // repeats "10", not iota: 10
	Max    = iota // back to iota: 4
)

func main() {
	fmt.Println("Low:", Low, "Medium:", Medium, "High:", High, "Urgent:", Urgent, "Max:", Max)
	fmt.Println("High == Urgent:", High == Urgent)
}
