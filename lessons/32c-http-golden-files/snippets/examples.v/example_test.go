package stock

import "fmt"

// Example is the package's own example: pkg.go.dev shows it at the top.
func Example() {
	s := Stock{}
	s.Add("tea", 3)
	s.Add("tea", 2)
	fmt.Println(s["tea"])
	// Output: 5
}

// ExampleStock_Low documents the method Low of the type Stock.
func ExampleStock_Low() {
	s := Stock{"tea": 1, "mugs": 12, "cups": 0}
	fmt.Println(s.Low(5))
	// Output: [cups tea]
}

// Map order changes between runs, so the lines are compared in any order.
func ExampleStock_Print() {
	s := Stock{"tea": 1, "mugs": 12, "cups": 0}
	s.Print()
	// Unordered output:
	// mugs: 12
	// tea: 1
	// cups: 0
}

// A suffix after an underscore gives a second example of the same thing.
func ExampleStock_Add_restock() {
	s := Stock{"tea": 1}
	for range 3 {
		s.Add("tea", 10)
	}
	fmt.Println("tea:", s["tea"])
	// Output:
	// tea: 31
}

// Without an output comment, an example is compiled but not run.
func ExampleStock_Low_none() {
	fmt.Println(Stock{}.Low(5))
}
