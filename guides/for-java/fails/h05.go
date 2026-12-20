// The Java habit: a List<?> parameter takes a list of anything.
package main

import "fmt"

func printAll(xs []any) {
	for _, x := range xs {
		fmt.Print(x, " ")
	}
	fmt.Println()
}

func main() {
	names := []string{"ana", "bo"}
	printAll(names)
}
