package slug

import "fmt"

func ExampleSlug() {
	fmt.Println(Slug("Learn Go, Testing!"))
	// Output: learn-go-testing
}
